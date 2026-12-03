require("treesitter-context").setup({
  max_lines = 3,
  mode = "topline",  -- ビューポートスクロール時のみ更新（カーソル移動では更新しない、パフォーマンス最適化）
})
