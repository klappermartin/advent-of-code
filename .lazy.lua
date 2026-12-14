local root = vim.fs.root(0, ".lazy.lua") or vim.fs.root(vim.fn.getcwd(), ".lazy.lua")
local bin = root .. "/.devenv/profile/bin/"

return {
  {
    "neovim/nvim-lspconfig",
    opts = {
      servers = {
        pyright = { enabled = false },
        basedpyright = {
          enabled = true,
          mason = false,
          cmd = { bin .. "basedpyright-langserver", "--stdio" },
          settings = { python = { pythonPath = bin .. "python3" } },
        },
        ruff = { mason = false, cmd = { bin .. "ruff", "server" } },
      },
    },
  },
}
