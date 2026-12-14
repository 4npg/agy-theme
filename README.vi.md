<p align="center">
  <img src="assets/logo.svg" alt="AGY Theme Logo" width="96" height="96" />
</p>

<h1 align="center">AGY Theme — Hình Nền ASCII Động & Thanh Trạng Thái Waybar</h1>

<p align="center">
  <a href="./README.md">English</a> | <strong>Tiếng Việt</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Engine-Pure%20Go-00ADD8?style=flat-square" alt="Pure Go" />
  <img src="https://img.shields.io/badge/Slash%20Hooks-0%20LLM%20Tokens-2ea043?style=flat-square" alt="0 LLM Tokens" />
  <img src="https://img.shields.io/badge/Themes-53%20C%E1%BA%A3nh%20(30%20T%E1%BB%91i%20%7C%2023%20S%C3%A1ng)-8957e5?style=flat-square" alt="53 Themes" />
  <img src="https://img.shields.io/badge/N%E1%BB%81n%20t%E1%BA%A3ng-Windows%20Terminal%20%2B%20AGY-0078D6?style=flat-square" alt="Windows Terminal" />
  <img src="https://img.shields.io/badge/Gi%E1%BA%A5y%20ph%C3%A9p-MIT-blue?style=flat-square" alt="MIT License" />
</p>

Bộ 53 chủ đề nghệ thuật ASCII động chạy hoàn toàn bằng một file **Pure Go duy nhất (`bin/agy-theme.exe`)**, đồng bộ liền mạch giữa **Windows Terminal** (hình nền GIF động/tĩnh, bảng màu `AGY <Tên>`, khung cửa sổ `AGY Hyprland`) và **Antigravity CLI (`agy`)** (`colorScheme`, thanh trạng thái `statusLine` kiểu Waybar/Hyprland, tiêu đề cửa sổ) — đổi theme chỉ **~30–50ms** và tốn **0 token LLM**.

---

## Xem Thực Tế Sản Phẩm

Toàn bộ hình nền GIF dưới đây được dựng trực tiếp từ engine ASCII Pure Go tích hợp sẵn (`bin/agy-theme.exe`):

| Jellyfish (`jelly` · Tối) | Fireflies (`fireflies` · Tối) |
| :---: | :---: |
| ![Xem trước theme Jellyfish](assets/previews/jelly.gif) | ![Xem trước theme Fireflies](assets/previews/fireflies.gif) |
| **Paper Boats (`boats` · Sáng)** | **Snowfall (`snow` · Sáng)** |
| ![Xem trước theme Paper Boats](assets/previews/boats.gif) | ![Xem trước theme Snowfall](assets/previews/snow.gif) |

### Giao Diện Thực Tế Trong Terminal

**Thanh trạng thái kiểu Hyprland / Waybar** (tự đổi bảng màu đồng bộ theo theme đang chọn):
```text
 NOR │ ✦ AGY │ plan │ gemini · med │ ⎇ main │ ◉ 0 │ ◒ 92% │ ▓▓▓░░░░░░░ 28%
```

**Bộ chọn theme tức thì kiểu Sublime Text (`agy-theme pick`)**:
```text
 AGY Theme Picker  [filter: jel_]                          1/53 matched
 ──────────────────────────────────────────────────────────────────────
 ▸ jelly        Jellyfish            dark    (đang preview trực tiếp)
   ...
 ──────────────────────────────────────────────────────────────────────
 ↑/↓/PgUp/PgDn xem trước ngay (120ms)  •  Enter áp dụng  •  Esc hoàn tác
```

---

## Dành Cho Ai & Giải Quyết Nhu Cầu Gì?

- **Lập trình viên ngồi terminal nhiều giờ trên Windows:** Muốn không gian làm việc với `agy` có chiều sâu và cảm hứng thay vì nền đen/trắng đơn điệu — gồm 30 cảnh tối + 23 cảnh sáng, 4 bộ ký tự (`ascii`, `braille`, `blocks`, `katakana`), tùy chỉnh độ mờ nền (`bg`) và bật/tắt chuyển động (`pause`/`play`) ngay khi cần tập trung đọc code.
- **Người thích "rice" terminal (phong cách Hyprland / Waybar / Neovim):** Muốn thanh statusline gọn đẹp (huy hiệu Vim `INS`/`NOR`/`VIS`, trạng thái agent, chế độ chạy, model, nhánh git, quota %, thanh ngữ cảnh) tự đồng bộ với nền GIF, bảng màu và thanh tab của Windows Terminal — không cần tự sửa tay `settings.json` hay chèn wrapper vào shell profile.
- **Người ưu tiên tốc độ phản hồi & tiết kiệm token:**
  - **0 token LLM:** `hooks.json` chặn trực tiếp lệnh `/agy-theme:theme ...` ngay tại `PreInvocation` trong Go và kết thúc luôn trước khi gọi mô hình AI.
  - **Đổi theme tốc độ Sublime (~30–50ms):** Áp màu, trạng thái và GIF đã cache ngay lập tức; cảnh nào chưa cache sẽ được render ngầm ở tiến trình nền tách biệt.
  - **Không cần cài thêm runtime:** Đóng gói sẵn `bin/agy-theme.exe` — cài xong là chạy, không cần Go, Node.js hay Python/Pillow.
  - **An toàn & khôi phục sạch sẽ:** Tự sao lưu cấu hình gốc của cả AGY và Windows Terminal ở lần kích hoạt đầu tiên, trả lại nguyên trạng khi chạy `/agy-theme:theme off`.

---

## Yêu Cầu Hệ Thống

- **Hệ điều hành:** Windows 10 / 11
- **CLI:** [Antigravity CLI (`agy`)](https://antigravity.google)
- **Terminal:** **Windows Terminal** (khuyên dùng để hiển thị hình nền GIF động/tĩnh, bảng màu và khung `AGY Hyprland`; nếu không có Windows Terminal, plugin tự hạ cấp êm sang đồng bộ riêng thanh trạng thái & màu của AGY)
- **Tùy chọn:** Font [Nerd Font](https://www.nerdfonts.com/) để hiện đủ icon pills (hoặc chuyển sang vạch ngăn tối giản với `/agy-theme:theme pills minimal`)

---

## Cài Đặt Nhanh (3 Bước)

1. **Tải mã nguồn plugin:**
   ```bash
   git clone https://github.com/4npg/agy-theme.git
   ```

2. **Cài plugin vào Antigravity CLI:**
   ```bash
   agy plugin install ./agy-theme
   ```

3. **Khởi động lại `agy`** (để `hooks.json` nạp `SessionStart` và `PreInvocation`), sau đó đổi thử theme đầu tiên với **0 token**:
   ```text
   /agy-theme:theme jelly
   ```

### Tùy Chọn: Gọi Nhanh `!agy-theme pick` Trong `agy` (Không Sửa Shell Profile)

Nếu bạn muốn gõ gọn `!agy-theme pick` ngay trong khung chat `agy` mà không đụng tới `.bashrc` hay `profile.ps1`, chạy một lệnh PowerShell sau để tạo shim trong thư mục `bin` mà `agy` tự nạp vào `PATH`:

```powershell
$bin = "$env:USERPROFILE\.gemini\antigravity-cli\bin"
New-Item -ItemType Directory -Force $bin | Out-Null
'@echo off`r`n"%USERPROFILE%\.gemini\config\plugins\agy-theme\bin\agy-theme.exe" %*' -replace '`r`n', "`r`n" | Set-Content -Encoding Ascii "$bin\agy-theme.cmd"
```

*(Để gõ gọn `agy-theme pick` cả ở cửa sổ PowerShell / Git Bash / CMD mở riêng ngoài `agy`, hãy thêm `%USERPROFILE%\.gemini\antigravity-cli\bin` vào Windows User `PATH`, hoặc gọi trực tiếp `"%USERPROFILE%\.gemini\config\plugins\agy-theme\bin\agy-theme.exe" pick`.)*

---

## Hướng Dẫn Sử Dụng

### 1. Chọn & Xem Trước Trực Tiếp Kiểu Sublime (`agy-theme pick`)

Lướt phím mũi tên để xem hình nền & bảng màu Windows Terminal đổi theo thời gian thực:

- **Ngay trong chat `agy` bằng shell escape:** `!agy-theme pick` *(gõ riêng lẻ — không ghép thêm `/agy-theme:theme` ở trước)*
- **Từ cửa sổ PowerShell / Git Bash / CMD riêng:** `"%USERPROFILE%\.gemini\config\plugins\agy-theme\bin\agy-theme.exe" pick` (hoặc `agy-theme pick [dark|light]` nếu đã thêm thư mục shim vào Windows `PATH`)

| Phím | Chức năng |
| --- | --- |
| Gõ chữ bất kỳ | Lọc nhanh theo ID hoặc tên hiển thị của theme |
| `Tab` | Đổi bộ lọc tông màu (`all` → `dark` → `light`) |
| `↑` / `↓` / `PgUp` / `PgDn` | Xem trước trực tiếp theme đang chọn trên Windows Terminal |
| `Enter` | Chốt áp dụng theme và lưu trạng thái |
| `Esc` / `Ctrl+C` | Hủy và khôi phục Windows Terminal về đúng trạng thái trước đó |

### 2. Lệnh Slash 0 Token Ngay Trong `agy`

> **Lưu ý:** Trong khung chat `agy`, hãy dùng `/agy-theme:theme ...`. Lệnh `/theme` viết tắt được `agy` dành riêng cho bộ chọn màu TUI mặc định của hệ thống.

| Lệnh | Tác dụng |
| --- | --- |
| `/agy-theme:theme list [dark\|light]` | Liệt kê đủ 53 cảnh có sẵn |
| `/agy-theme:theme <tên-cảnh>` | Chuyển theme đồng bộ (vd: `/agy-theme:theme jelly`, `/agy-theme:theme boats`) |
| `/agy-theme:theme random [dark\|light\|all]` | Chọn ngẫu nhiên một theme |
| `/agy-theme:theme animation <on\|off>` | Bật/tắt chuyển động nền ASCII (đổi giữa GIF động & GIF tĩnh 1 khung; tên tắt: `pause`, `play`) |
| `/agy-theme:theme glyphs <ascii\|braille\|blocks\|katakana>` | Đổi bộ ký tự ASCII trên cả hình nền GIF và thanh trạng thái |
| `/agy-theme:theme banner <0..5>` | Chỉnh số dòng dải banner ASCII ở đáy (mặc định `0` = chỉ hiện pills trên nền GIF toàn màn hình) |
| `/agy-theme:theme bg <0.0-1.0\|scene\|transparent>` | Chỉnh độ mờ ảnh nền Windows Terminal `backgroundImageOpacity` (`0.0–1.0`, mặc định `0.35`, `0` là ẩn ảnh) hoặc nền banner (`opacity` / `banner-bg`) |
| `/agy-theme:theme pills <pills\|minimal\|off>` | Chuyển giữa pills Nerd Font, thanh tối giản `│`, hoặc tắt statusline |
| `/agy-theme:theme colorscheme <auto\|terminal\|agy>` | `auto` đồng bộ theo Windows Terminal; hoặc ép dùng `terminal` / `agy` |
| `/agy-theme:theme vim <on\|off>` | Bật/tắt chế độ gõ Vim trong ô nhập lệnh `agy` (mặc định giữ nguyên cài đặt cũ) |
| `/agy-theme:theme backdrop <on\|off>` | Bật/tắt nhuộm màu tạm thời theo phiên qua TTY `OSC 10/11/12` (mặc định tắt) |
| `/agy-theme:theme prewarm [all\|dark\|light]` | Render và cache sẵn GIF hình nền song song đa luồng CPU |
| `/agy-theme:theme status` | Xem theme và cấu hình hiện tại |
| `/agy-theme:theme off` | Tắt plugin và khôi phục nguyên bản `settings.json` của cả AGY & Windows Terminal |

---

## Toàn Bộ 53 Cảnh ASCII Thủ Công

<details open>
<summary><strong>Theme Tối — Dark (30)</strong></summary>

`aurora` (Aurora), `lagoon` (Honu Lagoon), `koi` (Koi Pond), `jelly` (Jellyfish), `fireflies` (Fireflies), `moon` (Moonlit), `dunes` (Ember Dunes), `rain` (Night Rain), `lanterns` (Sky Lanterns), `galaxy` (Spiral Galaxy), `code` (Digital Rain), `retro` (Retro Sunset), `lava` (Lava Lamp), `catnap` (Starry Catnap), `supercell` (Supercell), `vents` (Black Smokers), `candles` (Candlelight), `neon` (Neon Alley), `blackhole` (Black Hole), `volcano` (Volcano), `starry` (Swirling Night), `radar` (Radar Scope), `saturn` (Ice Giant), `kelp` (Kelp Forest), `glitch` (Signal Glitch), `peacock` (Peacock Feathers), `blueprint` (Blueprint), `stainedglass` (Stained Glass), `christmas` (Christmas Eve), `santa` (Santa's Sleigh)

</details>

<details open>
<summary><strong>Theme Sáng — Light (23)</strong></summary>

`clouds` (Cloud Drift), `boats` (Paper Boats), `sakura` (Sakura), `snow` (Snowfall), `meadow` (Windy Meadow), `bamboo` (Bamboo Grove), `tide` (Morning Tide), `autumn` (Autumn Leaves), `alpine` (Alpine Dawn), `inkwash` (Ink Wash), `glacier` (Ice Cave), `balloons` (Hot Air Balloons), `reef` (Coral Reef), `popart` (Pop Art), `cranes` (Paper Cranes), `tea` (Matcha), `oasis` (Desert Oasis), `lavender` (Lavender Fields), `windmills` (Windmills), `island` (Island Palms), `opart` (Moire), `zen` (Zen Garden), `winter` (Winter Cabin)

</details>

---

## Sao Lưu An Toàn & Gỡ Cài Đặt Sạch

Ngay lần kích hoạt đầu tiên, `agy-theme` tự tạo bản sao lưu có thể hoàn tác cho cài đặt gốc của bạn:
- `~/.gemini/antigravity-cli/agy-theme-backup.json` (cấu hình Antigravity CLI)
- `~/.gemini/antigravity-cli/wt-settings-backup.json` (cấu hình Windows Terminal)

Để trả mọi thứ về nguyên trạng trước khi gỡ plugin:

```text
/agy-theme:theme off
```

Sau đó gỡ plugin từ terminal:

```bash
agy plugin uninstall agy-theme
```

*(Nếu file `settings.json` đang bị khóa hoặc lỗi định dạng khi khôi phục, `/agy-theme:theme off` sẽ báo lỗi rõ ràng và giữ nguyên bản sao lưu thay vì tắt ngầm.)*

---

## Build Từ Mã Nguồn & Kiểm Thử

Bạn chỉ cần Go 1.26+ và Node.js 20+ nếu muốn tùy biến engine rồi biên dịch lại `bin/agy-theme.exe`:

```bash
# Biên dịch binary Pure Go (tối giản & xóa đường dẫn máy local)
go build -trimpath -ldflags="-s -w" -o bin/agy-theme.exe ./cmd/agy-theme

# Chạy toàn bộ unit test Go + test kiểm tra plugin & README
go test -count=1 ./...
node --test tests/plugin-validate.test.mjs

# Kiểm duyệt nghiêm ngặt manifest, hooks, skill và rules của Antigravity plugin
agy plugin validate . --strict
```

---

## Ghi Nhận & Giấy Phép

- Thuật toán dựng 53 cảnh ASCII và danh mục màu được kế thừa & chuyển thể từ [`erlttt0/antigravity-ascii-wallpapers`](https://github.com/erlttt0/antigravity-ascii-wallpapers) (Giấy phép MIT).
- Phát hành theo [Giấy phép MIT](./LICENSE).
