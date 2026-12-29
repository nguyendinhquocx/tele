# tele (bản của Quốc)

Telegram trong terminal, dùng trên Windows + WezTerm. Fork từ [sorokin-vladimir/tele](https://github.com/sorokin-vladimir/tele); tính năng gốc và tài liệu đầy đủ xem ở đó và trong [`docs/`](docs/).

## Khác bản gốc

- Theme `quoc-mono`: chữ đen nền trắng, viền đen.
- Mở lại chat hoặc topic xem gần nhất.
- Bấm chuột chọn tin, bấm đúp để mở; bấm folder để chọn.
- Dán đường dẫn vào ô chat (hoặc kéo thả từ Explorer) thì gửi file; folder được nén zip. `Backspace` khi ô trống đổi lại thành chữ.
- Lưu file (`s`) thì đường dẫn được copy vào clipboard.
- Ô nhập: `\` rồi `Enter` xuống dòng, `Ctrl+C` xoá chữ và file đã đính (ô trống thì bấm hai lần mới thoát), `Esc` bỏ reply trước khi rời.
- Footer ghi rõ phím.
- Sửa trên Windows: con trỏ tàng hình trên nền trắng, màn hình vẽ sót khi cuộn qua ký tự lạ.
- Bỏ logo ở khung trống và lời chào khi thoát.

## Cài và cập nhật

Cần Git Bash và Go (script tự tải đúng phiên bản Go).

```
bash scripts/quoc-build.sh
```

Script chạy test, build, cài vào `%LOCALAPPDATA%\Programs\tele` và khởi động lại daemon. Sau đó đóng cửa sổ tele đang mở rồi mở lại.

Lấy bản mới của tác giả:

```
git fetch upstream && git merge upstream/main
bash scripts/quoc-build.sh
```

Nếu `README.md` conflict thì giữ bản này.

## Thiết lập máy mới

1. `git remote add upstream https://github.com/sorokin-vladimir/tele.git`
2. Chạy script build, thêm thư mục cài vào `PATH`.
3. Khôi phục bằng chezmoi: `~/.config/tele/`, PowerShell profile (lệnh `t`), `.wezterm.lua` (`Shift+Enter` xuống dòng trong tele).
4. Mở `tele` và quét QR. Phiên đăng nhập không được sao lưu.

Không dùng chezmoi thì chép `themes/quoc-mono.yml` vào `~/.config/tele/themes/` và khai trong `~/.config/tele/config.yml`:

```
ui:
  theme: quoc-mono
keybindings:
  composer:
    paste_image: "alt+v"
```

## Phím hay dùng

| Phím | Việc |
|---|---|
| `a` | viết |
| `Enter` / `Shift+Enter` | gửi / xuống dòng |
| `Alt+V` | dán ảnh |
| `Space` | menu của tin |
| `r` `e` `t` | trả lời, sửa, thả cảm xúc |
| `/` | tìm |
| `o` `y` `s` | mở, copy, lưu |
| `?` | toàn bộ phím |
| `q` | thoát |

Bôi đen và mở link bằng WezTerm: giữ `Shift` khi kéo hoặc bấm.

`t chats --unread` đọc tài khoản từ dòng lệnh. Gửi tin từ dòng lệnh đang tắt (`cli.account_commands: read`).

## Giấy phép

GPL-3.0, giữ theo bản gốc.
