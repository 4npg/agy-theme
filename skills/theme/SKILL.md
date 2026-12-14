---
name: theme
description: Switch between 53 procedural ASCII themes synced across Windows Terminal (animated/static GIF wallpaper, AGY color scheme, Hyprland window theme) and Antigravity CLI (colorScheme, Waybar statusline pills, title), or restore defaults cleanly.
argument-hint: "[<scene>|pick [<dark|light|query>]|list|random|animation <on|off>|pause|play|glyphs <ascii|braille|blocks|katakana>|banner <0..5>|bg <0.0-1.0|scene|transparent>|opacity <0.0-1.0>|banner-bg <scene|transparent>|pills <pills|minimal|off>|colorscheme <auto|terminal|agy>|vim <on|off>|backdrop <on|off>|prewarm [<all|dark|light>]|status|off|uninstall]"
---

# `/agy-theme:theme` — Antigravity CLI ASCII Themes

Use `/agy-theme:theme <args>` in AGY chat (note: bare `/theme` is reserved by `agy.exe`'s built-in color-scheme picker). By default, the `PreInvocation` hook intercepts `/agy-theme:theme` (and `/theme` when routed to the plugin) and executes it locally via `bin/agy-theme.exe` with **0 LLM tokens** (`systemMessage` + `terminate`).

For Sublime-style live `↑/↓` theme browsing in Windows Terminal, run the interactive picker directly in a TTY (`!<plugin-root>\bin\agy-theme.exe pick [dark|light|query]` or `.\bin\agy-theme.exe pick`).

Only follow the fallback steps below if the `PreInvocation` hook did not intercept this invocation.

## Locate the plugin root (fallback only)

Find the first directory containing `bin/agy-theme.exe`:
1. `$PLUGIN_ROOT` or `$AGY_PLUGIN_ROOT` (if set)
2. `~/.gemini/config/plugins/agy-theme` or `~/.gemini/config/plugins/antigravity-cli-ascii-themes`
3. `.agents/plugins/agy-theme` or `.agents/plugins/antigravity-cli-ascii-themes`
4. Current workspace or its `antigravity-cli-ascii-themes` folder if testing locally

## Execute (fallback only)

Run in a single shell command (replacing `<args>` with the user's arguments; if none were given, pass `list`):

- **PowerShell / Windows:**
  ```powershell
  $roots = @($env:PLUGIN_ROOT, $env:AGY_PLUGIN_ROOT, "$env:USERPROFILE\.gemini\config\plugins\agy-theme", "$env:USERPROFILE\.gemini\config\plugins\antigravity-cli-ascii-themes", ".agents\plugins\agy-theme", ".agents\plugins\antigravity-cli-ascii-themes", ".\antigravity-cli-ascii-themes", "."); $r = $roots | Where-Object { $_ -and (Test-Path "$_\bin\agy-theme.exe") } | Select-Object -First 1; & "$r\bin\agy-theme.exe" <args>
  ```
- **Bash (Git Bash / Unix):**
  ```bash
  for r in "$PLUGIN_ROOT" "$AGY_PLUGIN_ROOT" "$HOME/.gemini/config/plugins/agy-theme" "$HOME/.gemini/config/plugins/antigravity-cli-ascii-themes" ".agents/plugins/agy-theme" ".agents/plugins/antigravity-cli-ascii-themes" "./antigravity-cli-ascii-themes" "."; do [ -f "$r/bin/agy-theme.exe" ] && "$r/bin/agy-theme.exe" <args> && break; done
  ```

After running:
- Show the command output cleanly to the user.
- Note that `/agy-theme:theme <scene>` syncs both Windows Terminal (`AGY <Name>` color scheme, `AGY Hyprland` theme, Pure Go cached animated/static GIF wallpaper with instant color switch + detached background GIF render on cache miss) and AGY CLI (`colorScheme`, `statusLine`, `title`), with `banner` defaulting to `0` (pills only over the WT GIF), `/agy-theme:theme bg <0.0-1.0>` adjusting WT wallpaper opacity, `/agy-theme:theme prewarm [all|dark|light]` pre-rendering cached wallpapers concurrently, and `/agy-theme:theme off` restoring both `settings.json` files from backup.
- If this was the first time activating `/agy-theme:theme` (or if `statusLine`, `title`, or `editorMode` changed in `~/.gemini/antigravity-cli/settings.json`), mention briefly that running `/exit` and reopening `agy` (if needed) ensures `settings.json` changes such as `editorMode` take full effect immediately.
