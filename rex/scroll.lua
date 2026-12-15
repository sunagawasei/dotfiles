local function terminal(method, args)
  return rex.block.call("com.superlogical.terminal", method, args or {})
end

return function(key)
  return function()
    local process = terminal("process")
    local name = process and process.foreground and process.foreground.name
    if name ~= "codex" then return false end

    local modes = terminal("modes")
    if not modes or modes.screen ~= "alternate" then return false end
    local down = key == "j" or key == "d"
    local page = key == "d" or key == "u"
    local data = down and "\027[6~" or "\027[5~"
    if not page then
      -- 入力欄と最上行を避けて履歴の中にホイールを送る。
      local size = terminal("size")
      if not size then return false end
      local row = math.max(3, math.floor(size.rows / 3))
      data = string.format("\027[<%d;5;%dM", down and 65 or 64, row)
    end
    return terminal("write", { data = data }) ~= nil
  end
end
