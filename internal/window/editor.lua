-- aphelion's part of each Neovim the window starts. The binary holds this
-- file and gives it to Neovim with --cmd, before the user's configuration
-- loads, so nothing is written into that configuration (design.md D3 of
-- change 79, draft ADR 0023). The keys ctrl-h and ctrl-l and the question
-- about unsaved buffers are added to the table Aphelion.
Aphelion = {}
