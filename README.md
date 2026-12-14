<p align="center">
  <img src="assets/logo.svg" alt="AGY Theme Logo" width="96" height="96" />
</p>

<h1 align="center">AGY Theme — Live ASCII Wallpapers & Waybar Statusline</h1>

<p align="center">
  <strong>English</strong> | <a href="./README.vi.md">Tiếng Việt</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Engine-Pure%20Go-00ADD8?style=flat-square" alt="Pure Go" />
  <img src="https://img.shields.io/badge/Slash%20Hooks-0%20LLM%20Tokens-2ea043?style=flat-square" alt="0 LLM Tokens" />
  <img src="https://img.shields.io/badge/Themes-53%20Scenes%20(30%20Dark%20%7C%2023%20Light)-8957e5?style=flat-square" alt="53 Themes" />
  <img src="https://img.shields.io/badge/Platform-Windows%20Terminal%20%2B%20AGY-0078D6?style=flat-square" alt="Windows Terminal" />
  <img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT License" />
</p>

53 procedural animated ASCII themes powered by a single **Pure Go binary (`bin/agy-theme.exe`)** that unifies **Windows Terminal** (animated/static GIF wallpapers, `AGY <Name>` color schemes, `AGY Hyprland` window chrome) with **Antigravity CLI (`agy`)** (`colorScheme`, Hyprland/Waybar pills `statusLine`, and `title`) — switching themes in **~30–50ms** with **0 LLM tokens**.

---

## Live Product Preview

Every wallpaper below is rendered directly by the built-in Pure Go ASCII renderer (`bin/agy-theme.exe`):

| Jellyfish (`jelly` · Dark) | Fireflies (`fireflies` · Dark) |
| :---: | :---: |
| ![Jellyfish ASCII theme preview](assets/previews/jelly.gif) | ![Fireflies ASCII theme preview](assets/previews/fireflies.gif) |
| **Paper Boats (`boats` · Light)** | **Snowfall (`snow` · Light)** |
| ![Paper Boats ASCII theme preview](assets/previews/boats.gif) | ![Snowfall ASCII theme preview](assets/previews/snow.gif) |

### What You See in Your Terminal

**Hyprland / Waybar Statusline** (auto-colored to match your active theme):
```text
 NOR │ ✦ AGY │ plan │ gemini · med │ ⎇ main │ ◉ 0 │ ◒ 92% │ ▓▓▓░░░░░░░ 28%
```

**Sublime-Speed Interactive Live Picker (`agy-theme pick`)**:
```text
 AGY Theme Picker  [filter: jel_]                          1/53 matched
 ──────────────────────────────────────────────────────────────────────
 ▸ jelly        Jellyfish            dark    (live preview active)
   ...
 ──────────────────────────────────────────────────────────────────────
 ↑/↓/PgUp/PgDn live preview (120ms)  •  Enter apply  •  Esc revert
```

---

## Who Is This For & What Problem Does It Solve?

- **Developers spending hours inside `agy` on Windows** who want a lively, readable terminal workspace instead of a flat monochrome screen — with 30 dark + 23 light procedural scenes, 4 glyph sets (`ascii`, `braille`, `blocks`, `katakana`), adjustable background opacity, and instant `pause`/`play` whenever you want zero motion while reviewing code.
- **Terminal ricers (Hyprland / Waybar / Neovim fans)** who want cohesive colors, status pills (Vim mode, agent state, execution mode, model, git branch, quota %, context bar), and matching Windows Terminal wallpaper + tab chrome synced automatically — without hand-editing `settings.json` or hacking shell profiles.
- **Speed- and quota-conscious Antigravity CLI users** who do not want theme commands burning LLM tokens or taking seconds:
  - **0 LLM tokens:** `hooks.json` intercepts `/agy-theme:theme ...` via `PreInvocation` directly in Go and terminates before any model call.
  - **Sublime-speed switching (~30–50ms):** Applies colors, state, and cached GIFs immediately; uncached GIFs render silently in a detached background worker.
  - **Zero runtime dependencies:** Ships with compiled `bin/agy-theme.exe` — no Go, Node.js, or Python/Pillow required.
  - **Reversible by design:** Snapshots your original AGY and Windows Terminal settings on first run and restores both cleanly on `/agy-theme:theme off`.

---

## Requirements

- **OS:** Windows 10 / 11
- **CLI:** [Antigravity CLI (`agy`)](https://antigravity.google)
- **Terminal:** **Windows Terminal** (recommended for live GIF wallpapers, color schemes, and `AGY Hyprland` window chrome; if Windows Terminal is absent, the plugin gracefully falls back to AGY-only statusline and color sync)
- **Optional:** A [Nerd Font](https://www.nerdfonts.com/) for crisp Waybar pill icons (or switch to minimal ASCII separators with `/agy-theme:theme pills minimal`)

---

## Quick Install (3 Steps)

1. **Clone the repository:**
   ```bash
   git clone https://github.com/4npg/agy-theme.git
   ```

2. **Install the plugin into Antigravity CLI:**
   ```bash
   agy plugin install ./agy-theme
   ```

3. **Restart `agy`** (so `hooks.json` registers `SessionStart` and `PreInvocation`), then switch to your first theme with **0 tokens**:
   ```text
   /agy-theme:theme jelly
   ```

### Optional: Run `!agy-theme pick` Inside `agy` (Zero Shell Profile Edits)

To launch the interactive live picker inside `agy` chat by typing `!agy-theme pick` (without editing `.bashrc` or `profile.ps1`), create a tiny shim in Antigravity's `bin` directory (automatically on `PATH` inside `agy`):

```powershell
$bin = "$env:USERPROFILE\.gemini\antigravity-cli\bin"
New-Item -ItemType Directory -Force $bin | Out-Null
'@echo off`r`n"%USERPROFILE%\.gemini\config\plugins\agy-theme\bin\agy-theme.exe" %*' -replace '`r`n', "`r`n" | Set-Content -Encoding Ascii "$bin\agy-theme.cmd"
```

*(To also type bare `agy-theme pick` in standalone PowerShell / Git Bash / CMD windows outside `agy`, add `%USERPROFILE%\.gemini\antigravity-cli\bin` to your Windows User `PATH`, or invoke `"%USERPROFILE%\.gemini\config\plugins\agy-theme\bin\agy-theme.exe" pick` directly.)*

---

## Usage

### 1. Sublime-Speed Interactive Picker (Live Preview)

Preview all 53 themes directly on your Windows Terminal window as you move up and down:

- **Inside `agy` chat via shell escape:** `!agy-theme pick` *(type it on its own — do not prefix with `/agy-theme:theme`)*
- **In standalone PowerShell / Git Bash / CMD:** `"%USERPROFILE%\.gemini\config\plugins\agy-theme\bin\agy-theme.exe" pick` (or `agy-theme pick [dark|light]` if the shim folder is on your Windows `PATH`)

| Key | Action |
| --- | --- |
| Type letters | Fuzzy-filter by theme ID or display name |
| `Tab` | Cycle polarity filter (`all` → `dark` → `light`) |
| `↑` / `↓` / `PgUp` / `PgDn` | Live-preview highlighted theme in Windows Terminal |
| `Enter` | Commit selected theme & save state |
| `Esc` / `Ctrl+C` | Cancel and revert Windows Terminal cleanly |

### 2. Zero-Token Slash Commands Inside `agy`

> **Tip:** Always use `/agy-theme:theme ...` in `agy` chat. Bare `/theme` is reserved by `agy`'s built-in TUI theme selector.

| Command | What It Does |
| --- | --- |
| `/agy-theme:theme list [dark\|light]` | List all 53 available scenes |
| `/agy-theme:theme <scene>` | Switch to a unified theme (e.g. `/agy-theme:theme jelly`, `/agy-theme:theme boats`) |
| `/agy-theme:theme random [dark\|light\|all]` | Jump to a random theme |
| `/agy-theme:theme animation <on\|off>` | Toggle live ASCII motion (switches between animated & 1-frame static GIF; aliases: `pause`, `play`) |
| `/agy-theme:theme glyphs <ascii\|braille\|blocks\|katakana>` | Change procedural character style across wallpaper GIF and statusline |
| `/agy-theme:theme banner <0..5>` | Set bottom ASCII banner height in rows (default `0` = pills only over full-window wallpaper) |
| `/agy-theme:theme bg <0.0-1.0\|scene\|transparent>` | Adjust Windows Terminal `backgroundImageOpacity` (`0.0–1.0`, default `0.35`, `0` hides image) or banner background (`opacity` / `banner-bg` aliases) |
| `/agy-theme:theme pills <pills\|minimal\|off>` | Switch between Nerd Font pills, minimal `│` bar, or hidden statusline |
| `/agy-theme:theme colorscheme <auto\|terminal\|agy>` | `auto` syncs with Windows Terminal; force `terminal` or `agy` if desired |
| `/agy-theme:theme vim <on\|off>` | Toggle Vim editing mode in `agy` prompt (left untouched by default) |
| `/agy-theme:theme backdrop <on\|off>` | Toggle opt-in in-memory TTY `OSC 10/11/12` tint (off by default) |
| `/agy-theme:theme prewarm [all\|dark\|light]` | Pre-render and cache GIF wallpapers concurrently across CPU cores |
| `/agy-theme:theme status` | Display current active theme and settings |
| `/agy-theme:theme off` | Disable plugin and restore original AGY + Windows Terminal settings from backup |

---

## All 53 Procedural Themes

<details open>
<summary><strong>Dark Themes (30)</strong></summary>

`aurora` (Aurora), `lagoon` (Honu Lagoon), `koi` (Koi Pond), `jelly` (Jellyfish), `fireflies` (Fireflies), `moon` (Moonlit), `dunes` (Ember Dunes), `rain` (Night Rain), `lanterns` (Sky Lanterns), `galaxy` (Spiral Galaxy), `code` (Digital Rain), `retro` (Retro Sunset), `lava` (Lava Lamp), `catnap` (Starry Catnap), `supercell` (Supercell), `vents` (Black Smokers), `candles` (Candlelight), `neon` (Neon Alley), `blackhole` (Black Hole), `volcano` (Volcano), `starry` (Swirling Night), `radar` (Radar Scope), `saturn` (Ice Giant), `kelp` (Kelp Forest), `glitch` (Signal Glitch), `peacock` (Peacock Feathers), `blueprint` (Blueprint), `stainedglass` (Stained Glass), `christmas` (Christmas Eve), `santa` (Santa's Sleigh)

</details>

<details open>
<summary><strong>Light Themes (23)</strong></summary>

`clouds` (Cloud Drift), `boats` (Paper Boats), `sakura` (Sakura), `snow` (Snowfall), `meadow` (Windy Meadow), `bamboo` (Bamboo Grove), `tide` (Morning Tide), `autumn` (Autumn Leaves), `alpine` (Alpine Dawn), `inkwash` (Ink Wash), `glacier` (Ice Cave), `balloons` (Hot Air Balloons), `reef` (Coral Reef), `popart` (Pop Art), `cranes` (Paper Cranes), `tea` (Matcha), `oasis` (Desert Oasis), `lavender` (Lavender Fields), `windmills` (Windmills), `island` (Island Palms), `opart` (Moire), `zen` (Zen Garden), `winter` (Winter Cabin)

</details>

---

## Safe Backups & Clean Uninstall

On first activation, `agy-theme` saves reversible snapshots of your original settings:
- `~/.gemini/antigravity-cli/agy-theme-backup.json` (Antigravity CLI settings)
- `~/.gemini/antigravity-cli/wt-settings-backup.json` (Windows Terminal settings)

To restore everything cleanly and remove the plugin:

```text
/agy-theme:theme off
```

Then uninstall the plugin from your terminal:

```bash
agy plugin uninstall agy-theme
```

*(If a settings file is locked or malformed during restore, `/agy-theme:theme off` reports an error and preserves your backup instead of silently failing.)*

---

## Building From Source & Testing

You only need Go 1.26+ and Node.js 20+ if you want to modify the engine and rebuild `bin/agy-theme.exe`:

```bash
# Build Pure Go binary (stripped & path-trimmed)
go build -trimpath -ldflags="-s -w" -o bin/agy-theme.exe ./cmd/agy-theme

# Run full Go test suite + plugin & README validation tests
go test -count=1 ./...
node --test tests/plugin-validate.test.mjs

# Strictly validate Antigravity plugin manifest, hooks, skill, and rules
agy plugin validate . --strict
```

---

## Credits & License

- Procedural ASCII scene algorithms and theme catalog adapted from [`erlttt0/antigravity-ascii-wallpapers`](https://github.com/erlttt0/antigravity-ascii-wallpapers) (MIT License).
- Released under the [MIT License](./LICENSE).
