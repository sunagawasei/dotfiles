-- プラグインの導入(vim.pack)・hook・設定モジュール(lua/plugins/*.lua)の読込。

-- 初回導入の前に確認するか。lockfile から入れるプラグインがあるとき、一覧を 1 つのダイアログで聞く
local CONFIRM = false

-- 使わない組み込みプラグイン(gzip・tarPlugin・tohtml・tutor・zipPlugin)を無効にする
vim.g.loaded_gzip = 1
vim.g.loaded_tarPlugin = 1
vim.g.loaded_2html_plugin = 1
vim.g.loaded_tutor_mode_plugin = 1
vim.g.loaded_zipPlugin = 1

---@param msg string
---@param level? integer
local function notify(msg, level)
  vim.notify("pack: " .. msg, level or vim.log.levels.INFO)
end

-- hook --------------------------------------------------------------------------------------------

-- 実行中の hook の数。終了時に待つ(待たないと、headless 起動などの終了で hook が途中で切れる)
local running = 0

-- 版照合が済み、不一致が 1 件も無いときだけ true。自動 hook は版違いのコードを子プロセスや npm で動かさないよう、それまで走らせない
local verified = false
local mismatched = {} ---@type table<string, string> name -> 実際の HEAD

--- 子 nvim で Lua を実行するコマンド。読込済みの旧コードでなく、ディスク上の新しい revision のコードを使うため
---@param rtp string[]
---@param body string
local function child(rtp, body)
  local code = ("local ok, err = pcall(function() for _, p in ipairs(%s) do vim.opt.rtp:prepend(p) end %s end) if not ok then io.stderr:write(tostring(err), '\\n') vim.cmd('cquit 1') end"):format(
    vim.inspect(rtp),
    body
  )
  return { vim.v.progpath, "--headless", "-u", "NONE", "-i", "NONE", "-c", "lua " .. code, "-c", "qa!" }
end

-- name -> { run = fun(path): cmd, opts, install = on install too }
-- 外部コマンドか子 nvim で動かすので、update で読込済みの旧 Lua を使うことはない
local hooks = {
  ["fff.nvim"] = {
    install = true,
    run = function(path)
      local wait = 'local w = vim.wait vim.wait = function(...) return assert(w(...), "fff: download timed out") end ' -- 固定版は通常の timeout を error にしない
      return child({ path }, wait .. 'require("fff.download").download_or_build_binary()')
    end,
    -- 成否は binary の有無で決める(plugins.fff が未読込でも判定できるよう fff.lua の外に置く)。fff の Lua を読込済みなら再起動が要る
    after = function()
      if not require("utils.fff").binary_exists() then
        return false, "binary was not created"
      end
      local fff = package.loaded["plugins.fff"]
      if type(fff) == "table" and fff.activate() == "restart" then
        return true, "fff の Lua は読込済みのため、新しい binary は再起動後に使える"
      end
      return true
    end,
  },
  ["markdown-preview.nvim"] = {
    install = true,
    run = function(path)
      return { "npm", "install" }, { cwd = path .. "/app" }
    end,
    after = function(path)
      if not vim.uv.fs_stat(path .. "/app/node_modules") then
        return false, "app/node_modules was not created"
      end
      return true
    end,
  },
  -- 初回導入の parser は treesitter.lua が入れる。ここは導入済み parser の更新だけ
  ["nvim-treesitter"] = {
    run = function(path)
      local mason = vim.fs.joinpath(vim.fs.dirname(path), "mason.nvim")
      return child(
        { path, mason },
        [[
        require("mason").setup()
        local TS = require("nvim-treesitter")
        if not TS.get_installed then
          error("nvim-treesitter is not the main branch")
        end
        TS.setup({})
        local done, failed
        require("utils.treesitter").build(function()
          -- 一部の parser が失敗すると update は false を返す(err は無い)
          TS.update(nil, { summary = true }):await(function(err, ok)
            if err or ok ~= true then
              failed = err and tostring(err) or "some parsers failed to install or update"
            else
              done = true
            end
          end)
        end, function(msg)
          failed = msg
        end)
        vim.wait(10 * 60 * 1000, function()
          return done or failed
        end, 100)
        if failed or not done then
          error(failed or "timed out")
        end]]
      )
    end,
  },
}

---@param name string
---@param path string
local function run_hook(name, path)
  local ok, cmd, opts = pcall(hooks[name].run, path)
  if not ok then
    return notify(("%s: build failed\n%s"):format(name, cmd), vim.log.levels.ERROR)
  end
  running = running + 1
  local started, err = pcall(
    vim.system,
    cmd,
    vim.tbl_extend("force", { text = true }, opts or {}),
    vim.schedule_wrap(function(res)
      running = running - 1
      if res.code == 0 then
        local after = hooks[name].after
        local ok, good, note = true, true, nil
        if after then
          ok, good, note = pcall(after, path)
        end
        if not ok then
          good, note = false, good
        end
        if not good then
          return notify(
            ("%s: build failed (%s). Fix the cause and run :PackBuild %s"):format(name, note, name),
            vim.log.levels.ERROR
          )
        end
        if note then
          return notify(("%s: build done\n%s"):format(name, note), vim.log.levels.WARN)
        end
        return notify(name .. ": build done")
      end
      local out = vim.trim((res.stderr or "") .. (res.stdout or ""))
      notify(
        ("%s: build failed (exit %d). Fix the cause and run :PackBuild %s\n%s"):format(name, res.code, name, out),
        vim.log.levels.ERROR
      )
    end)
  )
  if not started then
    running = running - 1
    notify(("%s: build failed. Fix the cause and run :PackBuild %s\n%s"):format(name, name, err), vim.log.levels.ERROR)
  end
end

-- 更新で複数のプラグインが同時に変わるので、イベントが 1 秒途切れてから走らせる
-- (hook が他のプラグインのコード、例えば nvim-treesitter の hook が mason.nvim を、読む途中で checkout されないように)
local queue, timer = {}, vim.uv.new_timer()

local function flush()
  if not verified then
    return
  end
  local jobs = queue
  queue = {}
  for name, path in pairs(jobs) do
    run_hook(name, path)
  end
end

-- 最初の vim.pack.add より前に登録する(lockfile からの初回導入でも hook が走る)
vim.api.nvim_create_autocmd("PackChanged", {
  callback = function(ev)
    local d = ev.data
    local hook = hooks[d.spec.name]
    if hook and (d.kind == "update" or (d.kind == "install" and hook.install)) then
      queue[d.spec.name] = d.path
      timer:start(1000, 0, vim.schedule_wrap(flush))
    end
  end,
})

vim.api.nvim_create_autocmd("VimLeavePre", {
  callback = function()
    timer:stop()
    flush()
    vim.wait(10 * 60 * 1000, function()
      return running == 0
    end, 50)
  end,
})

-- hook が失敗すると vim.pack は再起動しても再実行しない。欠けた成果物はここから作り直す
vim.api.nvim_create_user_command("PackBuild", function(opts)
  if vim.g.pack_lock_mismatch then
    return notify("vim.pack is not used in this session (lock and list disagree)", vim.log.levels.ERROR)
  end
  local targets = opts.args ~= "" and { opts.args } or vim.tbl_keys(hooks)
  for _, name in ipairs(targets) do
    local ok, plugs = pcall(vim.pack.get, { name }, { info = false })
    local question = ("%s: checkout %s differs from the lock. Build anyway?"):format(name, mismatched[name])
    if not hooks[name] then
      notify(name .. " has no build step", vim.log.levels.WARN)
    elseif not ok then
      notify(plugs, vim.log.levels.ERROR)
    elseif not mismatched[name] or vim.fn.confirm(question, "&Yes\n&No", 2) == 1 then
      run_hook(name, plugs[1].path)
    end
  end
end, {
  nargs = "?",
  complete = function()
    return vim.tbl_keys(hooks)
  end,
  desc = "Re-run plugin build steps (fff, markdown-preview, nvim-treesitter)",
})

-- プラグイン ----------------------------------------------------------------------------------------

-- version 省略は既定ブランチ。lockfile の commit で入り、vim.pack.update で進む
local range = vim.version.range
local plugins = {
  { "b0o/SchemaStore.nvim" },
  { "akinsho/bufferline.nvim" },
  { "akinsho/toggleterm.nvim", version = range("*") },
  { "catgoose/nvim-colorizer.lua" },
  { "choplin/code-review.nvim" },
  { "coder/claudecode.nvim" },
  { "dmtrKovalenko/fff.nvim", version = range("^0.10.6") },
  { "fang2hou/blink-copilot" },
  { "folke/lazydev.nvim" },
  { "folke/noice.nvim" },
  { "folke/ts-comments.nvim" },
  { "folke/which-key.nvim" },
  { "hat0uma/csvview.nvim" },
  { "iamcco/markdown-preview.nvim" },
  { "leejh903/codex.nvim", version = "ea699ace144d6db24ad0fbb1973fd8bb398665f5" },
  { "leoluz/nvim-dap-go" },
  { "lewis6991/gitsigns.nvim" },
  { "mason-org/mason.nvim" },
  { "MeanderingProgrammer/render-markdown.nvim" },
  { "mfussenegger/nvim-dap" },
  { "mfussenegger/nvim-dap-python" },
  { "mfussenegger/nvim-lint" },
  { "MunifTanjim/nui.nvim" },
  { "neovim/nvim-lspconfig" },
  { "nvim-lua/plenary.nvim" },
  { "nvim-lualine/lualine.nvim" },
  { "nvim-mini/mini.ai" },
  { "nvim-mini/mini.bufremove" },
  { "nvim-mini/mini.icons" },
  { "nvim-mini/mini.indentscope" },
  { "nvim-mini/mini.misc" },
  { "nvim-mini/mini.pairs" },
  { "nvim-neotest/nvim-nio" },
  { "nvim-telescope/telescope.nvim" },
  { "nvim-tree/nvim-web-devicons" },
  { "nvim-treesitter/nvim-treesitter", version = "main" },
  { "nvim-treesitter/nvim-treesitter-context" },
  { "nvim-treesitter/nvim-treesitter-textobjects", version = "main" },
  { "petertriho/nvim-scrollbar", version = "v1" },
  { "pwntester/octo.nvim" },
  { "qvalentin/helm-ls.nvim" },
  { "rafamadriz/friendly-snippets" },
  { "rcarriga/nvim-dap-ui" },
  { "refractalize/oil-git-status.nvim" },
  { "saghen/blink.cmp", version = range("*") },
  { "sindrets/diffview.nvim" },
  { "stevearc/conform.nvim" },
  { "stevearc/oil.nvim" },
  { "tadmccorkle/markdown.nvim" },
  { "topaxi/pipeline.nvim" },
  { "willothy/flatten.nvim", version = "d92ca41e9c330f45c1b854a80c89c8488a9d730c" },
  { "zbirenbaum/copilot.lua" },
}

local specs = vim.tbl_map(function(p)
  return { src = "https://github.com/" .. p[1], version = p.version }
end, plugins)

-- lockfile の rev を add の前に控える(add は導入に失敗したプラグインの lock を書き直す)
local pack_dir = vim.fs.joinpath(vim.fn.stdpath("data"), "site", "pack", "core", "opt")
local lock_path = vim.fs.joinpath(vim.fn.stdpath("config"), "nvim-pack-lock.json")

---@return table<string, {rev?: string, src?: string}>
local function read_lock()
  local f = io.open(lock_path)
  if not f then
    return {}
  end
  local text = f:read("*a")
  f:close()
  local ok, lock = pcall(vim.json.decode, text)
  return ok and type(lock) == "table" and lock.plugins or {}
end

local names = vim.tbl_map(function(p)
  return p[1]:match("[^/]+$")
end, plugins)
local lock = read_lock()

-- vim.pack は lock の全件を lock の src から clone する。一覧と食い違うまま add も get も呼ばない
-- (意図して足す・外すときは NVIM_PACK_LOCK_UPDATE=1 で 1 度起動する)
local problems = {}
if vim.env.NVIM_PACK_LOCK_UPDATE ~= "1" then
  local listed = {}
  for i, name in ipairs(names) do
    listed[name] = true
    local e = lock[name]
    if type(e) ~= "table" or type(e.rev) ~= "string" or e.src ~= specs[i].src then
      problems[#problems + 1] = ("- %s: lock entry is missing, malformed or has another src (list: %s)"):format(
        name,
        specs[i].src
      )
    end
  end
  local locked = vim.fn.sort(vim.tbl_keys(lock))
  for _, name in ipairs(locked) do
    if not listed[name] then
      problems[#problems + 1] = ("- %s: in lock but not in list"):format(name)
    end
  end
end
local blocked = #problems > 0

--- checkout の HEAD(40 桁の sha)。git を起動せず .git を直接読む
---@param dir string
local function head_rev(dir)
  local function first_line(path)
    local f = io.open(path)
    if not f then
      return nil
    end
    local line = f:read("*l")
    f:close()
    return line
  end
  local head = first_line(dir .. "/.git/HEAD")
  local ref = head and head:match("^ref: (.+)$")
  if not ref then
    return head
  end
  local sha = first_line(dir .. "/.git/" .. ref)
  if sha then
    return sha
  end
  local f = io.open(dir .. "/.git/packed-refs")
  if f then
    for line in f:lines() do
      local packed, name = line:match("^(%x+) (.+)$")
      if name == ref then
        sha = packed
      end
    end
    f:close()
  end
  return sha
end

if blocked then
  vim.g.pack_lock_mismatch = true
  notify(
    "nvim-pack-lock.json and the plugin list disagree, so vim.pack was not run (it clones from the lock's src)."
      .. " All plugin config is skipped.\n"
      .. table.concat(problems, "\n")
      .. "\nRestore: git checkout nvim-pack-lock.json, or fix the list in config/pack.lua, then restart."
      .. " To add or remove a plugin on purpose, start once with NVIM_PACK_LOCK_UPDATE=1.",
    vim.log.levels.ERROR
  )
else
  -- plugin script は読込済みにせず(load = false)、init.lua の後の起動時 scan に 1 度だけ source させる
  local ok, err = pcall(vim.pack.add, specs, { load = false, confirm = CONFIRM })
  if not ok then
    notify(err, vim.log.levels.ERROR)
  end

  -- add は lockfile と違う rev の checkout を直さず、導入に失敗したプラグインは既定ブランチの先端で入れて lock も書き直す
  for _, name in ipairs(names) do
    local rev = (lock[name] or {}).rev
    if rev then
      local actual = head_rev(vim.fs.joinpath(pack_dir, name))
      if actual ~= rev then
        mismatched[name] = actual or "(not installed)"
      end
    end
  end
end

-- 版照合が済んだので、add 中に溜まった自動 hook を解放する(不一致があれば flush が止める)
verified = not (blocked or next(mismatched))
if verified and next(queue) then
  timer:start(1000, 0, vim.schedule_wrap(flush))
end

-- 設定モジュール -------------------------------------------------------------------------------------

-- この順で 1 つずつ require する。依存関係はこの順序とプラグイン一覧が唯一の場所
-- 1 つ失敗しても残りは動かす
local modules = {
  -- 先頭から: priority が高かったもの・他が前提にするもの
  "colorscheme", -- 他のモジュールがハイライトを参照・上書きする前に定義する
  "flatten", -- priority 1001。他の設定が argv や RPC を触る前に nest 判定を入れる
  "claudecode", -- priority 1000。WebSocket サーバーを早く起動する
  "mini-icons", -- nvim-web-devicons の preload を、それを使う oil・octo・telescope より前に置く
  "mini-bufremove", -- bufferline が使う
  "mason", -- PATH に mason の bin を足す。lsp・conform・lint・treesitter が実行ファイルを探す前に必要
  -- 言語サポート
  "treesitter", -- parser の導入に mason の tree-sitter CLI が要る。FileType の起動処理は他より先に張る
  "blink-cmp", -- lsp より先に補完の capabilities を設定する
  "lsp", -- mason の後(サーバーの実行ファイルを PATH から探す)
  "conform", -- mason の後(フォーマッタの実行ファイル)
  "lint", -- mason の後(リンタの実行ファイル)
  "schemastore", -- lsp の before_init が実行時に require する
  "lazydev", -- lua_ls への型情報。blink-cmp の source から参照される
  "copilot", -- blink-cmp の source から参照される
  "helm-ls",
  "csvview",
  -- 編集・移動・git・ツール
  "telescope", -- octo より前(octo の picker)
  "fff", -- 単体で動く(binary は PackChanged の hook が取得する)
  "octo", -- telescope・mini-icons の後
  "gitsigns", -- scrollbar より前(scrollbar の gitsigns handler が要る)
  "scrollbar", -- gitsigns の後
  "oil", -- mini-icons の後
  "diffview",
  "dap",
  "pipeline",
  "markdown",
  "markdown-preview",
  "render-markdown",
  "colorizer",
  "treesitter-context", -- treesitter の後
  "mini-indentscope",
  "code-review",
  "codex-context",
  -- UI を作り直すものと汎用の編集補助。他の設定が済んだ後に置く
  "which-key",
  "noice",
  "lualine",
  "bufferline", -- mini-icons・mini-bufremove の後
  "toggleterm",
  "mini-ai",
  "mini-pairs",
  "mini-misc",
  "ts-comments",
}

-- module が設定するプラグイン。既定は "<module>.nvim"(下の表は名前が違う・複数を設定するもの)
-- どれかの checkout が lockfile と違うと、その module は設定しない(版違いのコードを設定しない)
local module_plugins = {
  ["blink-cmp"] = { "blink.cmp", "blink-copilot", "friendly-snippets" },
  ["codex-context"] = { "codex.nvim" },
  ["mini-ai"] = { "mini.ai" },
  ["mini-bufremove"] = { "mini.bufremove" },
  ["mini-icons"] = { "mini.icons", "nvim-web-devicons" },
  ["mini-indentscope"] = { "mini.indentscope" },
  ["mini-misc"] = { "mini.misc" },
  ["mini-pairs"] = { "mini.pairs" },
  ["treesitter-context"] = { "nvim-treesitter-context" },
  colorizer = { "nvim-colorizer.lua" },
  copilot = { "copilot.lua" },
  dap = { "nvim-dap", "nvim-dap-ui", "nvim-dap-go", "nvim-dap-python", "nvim-nio" },
  lint = { "nvim-lint" },
  lsp = { "nvim-lspconfig" },
  oil = { "oil.nvim", "oil-git-status.nvim" },
  schemastore = { "SchemaStore.nvim" },
  scrollbar = { "nvim-scrollbar" },
  treesitter = { "nvim-treesitter", "nvim-treesitter-textobjects" },
}

---@param module string
---@return string? plugin lockfile と違うプラグイン
local function mismatched_plugin(module)
  for _, plugin in ipairs(module_plugins[module] or { module .. ".nvim" }) do
    if mismatched[plugin] then
      return plugin
    end
  end
end

local skipped = {} ---@type string[]
for _, name in ipairs(modules) do
  if blocked or mismatched_plugin(name) then
    skipped[#skipped + 1] = name
  else
    local loaded, mod_err = pcall(require, "plugins." .. name)
    if not loaded then
      notify(("plugins.%s failed\n%s"):format(name, mod_err), vim.log.levels.ERROR)
    end
  end
end

if next(mismatched) then
  local now = read_lock()
  local lines, rewritten = {}, {}
  for _, name in ipairs(names) do
    if mismatched[name] then
      lines[#lines + 1] = ("- %s: lock %s / checkout %s\n  delete %s"):format(
        name,
        lock[name].rev,
        mismatched[name],
        vim.fs.joinpath(pack_dir, name)
      )
      if (now[name] or {}).rev ~= lock[name].rev then
        rewritten[#rewritten + 1] = name
      end
    end
  end
  local msg = "Checkout differs from nvim-pack-lock.json. Skipped config: " .. table.concat(skipped, ", ")
  msg = msg .. "\n" .. table.concat(lines, "\n")
  msg = msg
    .. "\nAuto build hooks are off for this session: after fixing, run :PackBuild for the builds that were missed."
  msg = msg .. "\nRestore: delete the directories above, then restart (the lock rev is fetched again)."
  msg = msg .. "\nIf this notice returns, the lock's rev or src is unreachable: fix nvim-pack-lock.json."
  if #rewritten > 0 then
    msg = msg
      .. "\nThe lock was rewritten for "
      .. table.concat(rewritten, ", ")
      .. ": restore nvim-pack-lock.json from git first."
  end
  notify(msg, vim.log.levels.ERROR)
end
