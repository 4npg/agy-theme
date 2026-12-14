---
trigger: model_decision
description: Guidance when the user asks to change AGY CLI theme, toggle ASCII animation, or configure agy-theme.
---

# `agy-theme` Rules

- Route all Windows Terminal (`settings.json`) and AGY CLI (`~/.gemini/antigravity-cli/settings.json`) theme, wallpaper GIF, animation, glyph, banner, opacity, statusline, title, and Vim changes through the Pure Go `agy-theme` engine (`bin/agy-theme.exe`, source `cmd/agy-theme` & `internal/`) so reversible backups (`agy-theme-backup.json` and `wt-settings-backup.json`) remain intact.
- Never modify non-Windows-Terminal terminal emulator config files (such as Kitty, Ghostty, WezTerm, or iTerm2) or inject shell profile wrappers (`profile.ps1`, `.bashrc`, `.bash_profile`).
