local fzf = require("fzf-lua")
local gh = require("octo.gh")
local queries = require("octo.gh.queries")
local utils = require("octo.utils")
local dropdown_opts = require("octo.pickers.fzf-lua.pickers.utils").dropdown_opts

local function select_team(teams, cb)
  local ids = {}
  local names = {}
  for _, team in ipairs(teams) do
    if type(team) == "table" and team.id and team.name then
      ids[team.name] = team.id
      table.insert(names, team.name)
    end
  end
  if #names == 0 then
    return
  end
  fzf.fzf_exec(names, vim.tbl_deep_extend("force", dropdown_opts, {
    actions = {
      enter = function(selected)
        local id = ids[selected[1]]
        if id then
          cb(id)
        end
      end,
    },
  }))
end

return function(cb)
  local entries = {}
  local search_failed = false

  local function search(query)
    local prompt = query[1]
    if utils.is_blank(prompt) then
      return {}
    end

    -- gh の -F は数字や true を型変換する。GraphQL の検索語は常に -f で渡す。
    local ok, output, stderr = pcall(gh.api.graphql, {
      query = queries.users,
      f = { prompt = prompt },
      paginate = true,
      opts = { mode = "sync" },
    })
    local pages_ok, pages = pcall(utils.get_pages, ok and output or "")
    local users = {}
    local found_page = false
    for _, page in ipairs(pages_ok and pages or {}) do
      local nodes = type(page) == "table" and vim.tbl_get(page, "data", "search", "nodes")
      if type(nodes) == "table" then
        found_page = true
        for _, user in ipairs(nodes) do
          if type(user) == "table" and user.id and user.login then
            local teams = vim.tbl_get(user, "teams", "nodes")
            if not user.teams then
              users[user.id] = { id = user.id, login = user.login }
            elseif type(teams) == "table" and #teams > 0 then
              local org = users[user.id] or { id = user.id, login = user.login, teams = {} }
              vim.list_extend(org.teams, teams)
              users[user.id] = org
            end
          end
        end
      end
    end

    if not found_page and not search_failed then
      local detail = ok and not utils.is_blank(stderr) and ("\n" .. stderr) or ""
      vim.notify("Octo: GitHub user search failed" .. detail, vim.log.levels.WARN)
    end
    search_failed = not found_page

    local results = {}
    for _, user in pairs(users) do
      local label = user.login
      if user.teams then
        label = string.format("%s (%d)", label, #user.teams)
      end
      local line = user.id .. " " .. label
      entries[line] = user
      table.insert(results, line)
    end
    return results
  end

  fzf.fzf_live(search, vim.tbl_deep_extend("force", dropdown_opts, {
    fzf_opts = { ["--delimiter"] = " ", ["--with-nth"] = "2.." },
    actions = {
      enter = function(selected)
        local user = entries[selected[1]]
        if not user then
          return
        end
        if user.teams then
          select_team(user.teams, cb)
        else
          cb(user.id)
        end
      end,
    },
  }))
end
