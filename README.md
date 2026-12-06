# Rupa

> RUPA. Framework UI mobile berbasis Go, dibangun dari nol. **v1 hanya menargetkan Android.**

![status](https://img.shields.io/badge/status-pre--alpha-red)
![go](https://img.shields.io/badge/go-1.22+-00ADD8)
![platform](https://img.shields.io/badge/platform-android-3DDC84)

## Tujuan

Membuat app Android dengan UI yang digambar sendiri oleh framework (bukan widget native), seluruhnya ditulis dengan Go.

**Dalam scope v1:** window & lifecycle, renderer 2D (OpenGL ES), touch input, layout (Row/Column/Stack/Flex), widget dasar (Button, Label, Image, List, TextField), CLI build.

**Di luar scope v1:** iOS, aksesibilitas penuh, hot reload, teks non-Latin/RTL kompleks, kamera/sensor.

## Status

| Milestone | Isi | Status |
|---|---|---|
| M0 | Setup NDK + hello world GameActivity | ⬜ |
| M1 | Window & game loop (Android + desktop) | ⬜ |
| M2 | Renderer 2D | ⬜ |
| M3 | Input & event | ⬜ |
| M4 | Layout & widget dasar | ⬜ |
| M5 | Teks & keyboard | ⬜ |
| M6 | CLI & app demo → v0.1 | ⬜ |

## Prasyarat

- Go 1.22+
- Android Studio (atau command-line tools) dengan **SDK Platform** dan **NDK** (r26+)
- JDK 17
- Perangkat Android dengan USB debugging aktif (atau emulator)
- `adb` ada di PATH

## Setup

```bash
git clone <repo-url> gofw && cd gofw
cp .env.example .env
```

Di Windows PowerShell, gunakan CLI langsung. Makefile bersifat opsional:

```powershell
Copy-Item .env.example .env
go run ./cmd/rupa doctor
go run ./examples/home
go run ./cmd/rupa run desktop
go run ./cmd/rupa build android
go run ./cmd/rupa run android
```

Untuk memasang CLI agar bisa dipanggil dari mana saja:

```powershell
go install ./cmd/rupa
rupa doctor
rupa run android
```

## Struktur proyek

```
core/       geometry, color, event, layout   (TANPA dependensi platform)
render/     interface Renderer + implementasi GLES
platform/   interface Window/Input + android/ dan desktop/
widget/     Button, Label, Image, List, TextField
cmd/rupa/   CLI build tool (rupa init | doctor | run | build)
examples/   app demo (todo, ...)
docs/       dokumentasi arsitektur & ADR
```

**Aturan dependensi:** `core` dan `widget` tidak boleh meng-import `platform`. Semua akses ke OS lewat interface.

## Konfigurasi (.env)

Lihat `.env.example` untuk daftar lengkap. Variabel terpenting:

| Variabel | Fungsi |
|---|---|
| `ANDROID_HOME` | Lokasi Android SDK |
| `ANDROID_NDK_HOME` | Lokasi NDK |
| `ANDROID_MIN_SDK` / `ANDROID_TARGET_SDK` | Level API |
| `APP_ID` | Package name app demo |
| `ANDROID_ABIS` | ABI yang dibuild (`arm64-v8a`, ...) |
| `DEV_BACKEND` | `desktop` atau `android` |

## Arsitektur singkat

Lihat [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Roadmap

Plan detail per milestone ada di [docs/ROADMAP.md](docs/ROADMAP.md).

## Kontribusi

Belum dibuka. Proyek ini masih tahap eksplorasi pribadi.

## Lisensi

TBD (pertimbangkan MIT atau BSD-3-Clause).
