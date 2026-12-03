# Daylist — Todo Desktop untuk Ubuntu

Aplikasi desktop Todo List dengan GoFiber sebagai REST API lokal, Wails sebagai jendela desktop, GORM + SQLite sebagai database, dan HTML/CSS/JavaScript untuk tampilan.

## Fitur versi awal
- Tambah, edit, dan hapus tugas
- Tandai tugas selesai/belum selesai
- Kategori dan prioritas (rendah/sedang/tinggi)
- Deadline tanggal dan jam
- Pengingat desktop sekitar 10 menit sebelum deadline (selama aplikasi terbuka)
- Pencarian, filter, statistik
- Database SQLite tersimpan lokal

## Persyaratan Ubuntu 24.04
- Go 1.22 atau lebih baru
- Wails v2 (library Go; dependency diambil lewat Go Modules)
- GCC, GTK3, WebKitGTK 4.1

Pasang paket sistem:

```bash
sudo apt update
sudo apt install -y build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev libayatana-appindicator3-dev libnotify-bin
```

## Mengambil dependency Go

Dari folder proyek:

```bash
go mod tidy
```

## Menjalankan mode development

```bash
go run .
```

## Build executable Linux

```bash
go build -o daylist .
./daylist
```

File `daylist` adalah executable desktop Linux. Karena file HTML/CSS/JS di-embed ke dalam binary, frontend tidak perlu disalin terpisah.

## Database

Database disimpan di:

```text
~/.config/todo-desktop/todo.db
```

Database terpisah dari executable, sehingga tugas tetap tersimpan ketika aplikasi di-build ulang.

## Catatan pengingat

Aplikasi memeriksa deadline setiap 30 detik dan memunculkan notifikasi melalui `notify-send` sekitar 10 menit sebelum deadline. Pengingat hanya aktif saat aplikasi sedang berjalan. Pastikan notifikasi desktop Ubuntu diizinkan.

## Struktur folder

```text
todo-desktop/
├── main.go
├── config/database.go
├── models/task.go
├── handlers/task.go
├── frontend/index.html
├── frontend/public/css/style.css
├── frontend/public/js/app.js
├── go.mod
└── README.md
```
