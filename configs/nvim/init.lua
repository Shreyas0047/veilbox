-- ===================================================================
-- Veilbox Linux — DevOps Neovim Configuration (Tokyo Night)
-- Ultra-fast, zero-bloat, keyboard-driven workstation for DevOps & SRE
-- ===================================================================

local opt = vim.opt
local g = vim.g

-- 1. Leader key
g.mapleader = " "
g.maplocalleader = " "

-- 2. General Settings
opt.number = true
opt.relativenumber = true
opt.mouse = "a"
opt.clipboard = "unnamedplus" -- System clipboard via wl-clipboard / xclip
opt.termguicolors = true
opt.signcolumn = "yes"
opt.cursorline = true
opt.scrolloff = 8
opt.sidescrolloff = 8

-- 3. Indentation (Standard 2 spaces for YAML, Kubernetes & Terraform)
opt.tabstop = 2
opt.shiftwidth = 2
opt.softtabstop = 2
opt.expandtab = true
opt.autoindent = true
opt.smartindent = true

-- 4. Search & Performance
opt.ignorecase = true
opt.smartcase = true
opt.hlsearch = true
opt.incsearch = true
opt.updatetime = 200
opt.timeoutlen = 300
opt.swapfile = false
opt.backup = false
opt.undofile = true -- Persistent undo across sessions

-- 5. Tokyo Night Colorscheme Palette (Native Highlights)
local tokyo = {
  bg = "#1a1b26",
  bg_dark = "#15161e",
  bg_highlight = "#24283b",
  terminal_black = "#414868",
  fg = "#c0caf5",
  fg_dark = "#a9b1d6",
  fg_gutter = "#565f89",
  blue = "#7aa2f7",
  cyan = "#7dcfff",
  purple = "#bb9af7",
  orange = "#ff9e64",
  yellow = "#e0af68",
  green = "#9ece6a",
  teal = "#2ac3de",
  red = "#f7768e",
  border = "#414868",
}

-- Apply Tokyo Night Highlight Groups
local hl = function(group, opts)
  vim.api.nvim_set_hl(0, group, opts)
end

hl("Normal", { fg = tokyo.fg, bg = tokyo.bg })
hl("NormalFloat", { fg = tokyo.fg, bg = tokyo.bg_dark })
hl("FloatBorder", { fg = tokyo.blue, bg = tokyo.bg_dark })
hl("LineNr", { fg = tokyo.fg_gutter })
hl("CursorLine", { bg = tokyo.bg_highlight })
hl("CursorLineNr", { fg = tokyo.blue, bold = true })
hl("Comment", { fg = tokyo.fg_gutter, italic = true })
hl("String", { fg = tokyo.green })
hl("Function", { fg = tokyo.blue })
hl("Statement", { fg = tokyo.purple })
hl("Keyword", { fg = tokyo.purple, italic = true })
hl("Identifier", { fg = tokyo.cyan })
hl("Type", { fg = tokyo.teal })
hl("Constant", { fg = tokyo.orange })
hl("Special", { fg = tokyo.yellow })
hl("SignColumn", { bg = tokyo.bg })
hl("StatusLine", { fg = tokyo.fg, bg = tokyo.bg_highlight })
hl("StatusLineNC", { fg = tokyo.fg_gutter, bg = tokyo.bg_dark })
hl("Pmenu", { fg = tokyo.fg, bg = tokyo.bg_highlight })
hl("PmenuSel", { fg = tokyo.bg, bg = tokyo.blue, bold = true })
hl("Search", { fg = tokyo.bg, bg = tokyo.cyan })
hl("IncSearch", { fg = tokyo.bg, bg = tokyo.orange })

-- 6. DevOps Filetype Detection
vim.filetype.add({
  extension = {
    tf = "terraform",
    tofu = "terraform",
    tfvars = "terraform",
    hcl = "hcl",
  },
  filename = {
    ["Chart.yaml"] = "yaml.helm",
    ["values.yaml"] = "yaml.helm",
    ["Jenkinsfile"] = "groovy",
    ["Containerfile"] = "dockerfile",
    ["Dockerfile"] = "dockerfile",
  },
  pattern = {
    [".*/templates/.*%.ya?ml"] = "yaml.helm",
    [".*k8s.*%.ya?ml"] = "yaml.k8s",
    [".*deploy.*%.ya?ml"] = "yaml.k8s",
  },
})

-- 7. Diagnostic Signs & Configuration
local signs = { Error = " ", Warn = " ", Hint = "󰌵 ", Info = " " }
for type, icon in pairs(signs) do
  local group = "DiagnosticSign" .. type
  hl(group, { fg = (type == "Error" and tokyo.red) or (type == "Warn" and tokyo.yellow) or tokyo.blue })
end

vim.diagnostic.config({
  virtual_text = { prefix = "●" },
  signs = true,
  underline = true,
  update_in_insert = false,
  severity_sort = true,
})

-- 8. Essential Keybindings for DevOps
local map = vim.keymap.set

-- Quick save & quit
map("n", "<leader>w", "<cmd>w<CR>", { desc = "Save File" })
map("n", "<leader>q", "<cmd>q<CR>", { desc = "Quit" })

-- Clear search highlight
map("n", "<Esc>", "<cmd>nohlsearch<CR>", { desc = "Clear Search" })

-- Window navigation
map("n", "<C-h>", "<C-w>h", { desc = "Move to Left Window" })
map("n", "<C-j>", "<C-w>j", { desc = "Move to Bottom Window" })
map("n", "<C-k>", "<C-w>k", { desc = "Move to Top Window" })
map("n", "<C-l>", "<C-w>l", { desc = "Move to Right Window" })

-- File explorer (Netrw styled)
g.netrw_banner = 0
g.netrw_winsize = 25
map("n", "<leader>e", "<cmd>Explore<CR>", { desc = "Open File Explorer" })

-- Quick JSON/YAML formatting with external CLI tools if installed
map("n", "<leader>fj", "<cmd>%!jq .<CR>", { desc = "Format Buffer with jq" })
map("n", "<leader>fy", "<cmd>%!yq -P .<CR>", { desc = "Format Buffer with yq" })

-- Floating terminal tools from within Neovim
local function open_floating_term(cmd)
  local width = math.floor(vim.o.columns * 0.85)
  local height = math.floor(vim.o.lines * 0.85)
  local buf = vim.api.nvim_create_buf(false, true)
  local win = vim.api.nvim_open_win(buf, true, {
    relative = "editor",
    width = width,
    height = height,
    col = math.floor((vim.o.columns - width) / 2),
    row = math.floor((vim.o.lines - height) / 2),
    style = "minimal",
    border = "rounded",
  })
  vim.fn.termopen(cmd)
  vim.cmd("startinsert")
end

map("n", "<leader>k", function() open_floating_term("k9s") end, { desc = "Launch K9s in Floating Window" })
map("n", "<leader>g", function() open_floating_term("lazygit") end, { desc = "Launch Lazygit in Floating Window" })
map("n", "<leader>b", function() open_floating_term("btop") end, { desc = "Launch Btop in Floating Window" })
