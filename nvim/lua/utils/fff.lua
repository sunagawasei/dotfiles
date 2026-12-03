local M = {}

-- fff.rust が探す配置と同じ: <plugin>/target/release と $CARGO_TARGET_DIR/release の lib(fff_nvim).<ext>
function M.binary_exists()
  local os_name = vim.uv.os_uname().sysname:lower()
  local ext = os_name == "darwin" and "dylib" or os_name:match("windows") and "dll" or "so"
  local dirs =
    { vim.fs.joinpath(vim.fn.stdpath("data"), "site", "pack", "core", "opt", "fff.nvim", "target", "release") }
  if vim.env.CARGO_TARGET_DIR then
    dirs[#dirs + 1] = vim.env.CARGO_TARGET_DIR .. "/release"
  end
  for _, dir in ipairs(dirs) do
    for _, file in ipairs({ "libfff_nvim." .. ext, "fff_nvim." .. ext }) do
      local stat = vim.uv.fs_stat(dir .. "/" .. file)
      if stat and stat.type == "file" then
        return true
      end
    end
  end
  return false
end

return M
