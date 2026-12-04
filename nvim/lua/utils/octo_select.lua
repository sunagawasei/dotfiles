return function(select_default)
  return function(items, opts, on_choice)
    -- 詳細メニューは Octo の picker 設定を経由しないため、ここで Telescope に渡す。
    if vim.bo.filetype ~= "octo" or not opts or opts.prompt ~= "Select an option:" then
      return select_default(items, opts, on_choice)
    end

    local actions = require("telescope.actions")
    local format_item = opts.format_item or tostring
    local theme = require("telescope.themes").get_cursor({
      layout_config = { width = 48, height = 12 },
      previewer = false,
    })
    require("telescope.pickers").new(theme, {
      prompt_title = opts.prompt,
      finder = require("telescope.finders").new_table({
        results = items,
        entry_maker = function(item)
          local label = format_item(item)
          return { value = item, display = label, ordinal = label }
        end,
      }),
      sorter = require("telescope.config").values.generic_sorter(theme),
      attach_mappings = function(prompt_bufnr, map)
        local choice
        actions.select_default:replace(function()
          local picker = require("telescope.actions.state").get_current_picker(prompt_bufnr)
          local selection = picker:get_selection()
          if selection and picker.manager:num_results() > 0 then
            choice = selection
            actions.close(prompt_bufnr)
          end
        end)
        actions.close:enhance({
          post = function()
            vim.schedule(function()
              on_choice(choice and choice.value, choice and choice.index)
            end)
          end,
        })
        map("i", "<Esc>", actions.close)
        return true
      end,
    }):find()
  end
end
