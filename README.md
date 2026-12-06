# Rupa

> RUPA. Framework UI mobile berbasis Go, dibangun dari nol. **v1 menargetkan Android (termasuk MuMu Player / emulator) dengan dukungan iterasi desktop.**

![status](https://img.shields.io/badge/status-pre--alpha-red)
![go](https://img.shields.io/badge/go-1.22+-00ADD8)
![platform](https://img.shields.io/badge/platform-android-3DDC84)

## Tujuan

Membuat app Android dengan UI yang digambar sendiri oleh framework (bukan widget native), seluruhnya ditulis dengan Go.

**Dalam scope v1:** window & lifecycle (`ANativeActivity`), renderer 2D (OpenGL ES 3.0 dengan scaling DPI), touch/scroll/key input, layout (`Row`/`Column`/`Stack`/`Flex`), widget dasar (`Button`, `Label`, `Image`, `List`, `TextField`), serta CLI build & deployment (`rupa`).

**Di luar scope v1:** iOS, aksesibilitas penuh, hot reload, teks non-Latin/RTL kompleks, kamera/sensor.

## Status

| Milestone | Isi | Status |
|---|---|---|
| M0 | Setup NDK + hello world `ANativeActivity` | ✅ |
| M1 | Window, EGL & lifecycle loop (Android + desktop) | ✅ |
| M2 | Renderer 2D (GLES 3.0 batching, clip, DPI scaling) | ✅ |
| M3 | Input & event (touch, scroll, keyboard) | ✅ |
| M4 | Layout & widget dasar (`Row`, `Column`, `Button`, `Label`, `List`, `TextField`) | ✅ |
| M5 | Teks atlas & soft keyboard JNI/NativeActivity | 🟨 |
| M6 | CLI `rupa`, auto-signing APK & app demo (`todo`, `home`, `counter`) | ✅ |

## Prasyarat

- **Go 1.22+**
- **Android Studio** atau **Command-line Tools** dengan **SDK Platform (API 34+)**, **Build-Tools**, dan **NDK (r26+)**
- **JDK 17** (`keytool` & `apksigner`)
- **MuMu Player**, emulator Android, atau perangkat Android dengan USB debugging aktif (`adb`)

## Setup & Instalasi Dependensi

```bash
git clone https://github.com/Rivan012/rupa.git && cd rupa
```

Jalankan satu perintah sesuai OS untuk menyiapkan `.env`, mengunduh dependensi Go (`go mod download`), memeriksa/menginstal komponen Android SDK (`sdkmanager`), membuat `keys/debug.keystore`, dan memasang CLI global `rupa`:

```powershell
# Windows (PowerShell)
.\rupa.ps1 setup
```

```cmd
:: Windows (CMD)
rupa.cmd setup
```

```bash
# macOS / Linux / Git Bash
./rupa.sh setup
```

*(Alias `install` dan `deps` juga tersedia, misalnya `.\rupa.ps1 deps`. Tanpa memasang global, ganti `rupa` pada contoh di bawah dengan `.\rupa.ps1`, `rupa.cmd`, atau `./rupa.sh`.)*

## Perintah CLI (`rupa`)

| Perintah | Fungsi |
|---|---|
| `rupa setup [--tidy] [--connect-mumu]` | Bootstrap `.env`, unduh dependensi Go, cek/instal SDK via `sdkmanager`, buat debug keystore, dan pasang CLI global `rupa` |
| `rupa doctor` | Cek kesiapan Go, `ANDROID_HOME`, `ANDROID_NDK_HOME`, `build-tools`, `sdkmanager`, `keytool`, keystore, dan perangkat `adb` |
| `rupa devices [--connect-mumu]` | Daftar perangkat/emulator Android terhubung; `--connect-mumu` mencoba `adb connect` ke port MuMu (`16384` / `7555`) |
| `rupa run android [todo\|home\|counter\|<pkg>]` | Build, align & sign APK, install via `adb`, lalu jalankan di Android/MuMu |
| `rupa run desktop [todo\|home\|counter\|<pkg>]` | Jalankan aplikasi contoh atau paket target di desktop |
| `rupa build android [all\|todo\|home\|counter\|<pkg>]` | Build APK (`zipalign` + `apksigner`); target `all` membuild seluruh app contoh |
| `rupa build desktop [all\|todo\|home\|counter\|<pkg>]` | Kompilasi binary desktop |
| `rupa test [flags/pkg...]` | Jalankan seluruh unit test proyek |
| `rupa logs [--clear] [--device=...]` | Stream `adb logcat` untuk tag `rupa`, `gofw`, `GoLog`, dan `AndroidRuntime` |
| `rupa clean` | Hapus direktori `build/` dan `dist/` |
| `rupa init <dir> [--module=...] [--app-id=...]` | Buat kerangka aplikasi baru yang siap jalan di desktop & Android |
| `rupa version` | Tampilkan versi CLI `rupa` |

## Menjalankan di MuMu Player / Android

1. Pastikan MuMu Player aktif (bisa dicek atau dihubungkan otomatis lewat `rupa devices --connect-mumu`).
2. Build, install, dan luncurkan aplikasi ke MuMu:

```powershell
rupa run android          # menjalankan examples/todo (default)
rupa run android home     # menjalankan examples/home
rupa run android counter  # menjalankan examples/counter
rupa logs                 # memantau log aplikasi
```

Build Android otomatis mengompilasi `libgofw.so` untuk ABI `arm64-v8a` & `x86_64`, mengekspor `ANativeActivity_onCreate`, menjalankan `zipalign -f -p 4`, dan menandatangani APK memakai `apksigner` (`keys/debug.keystore` atau keystore release dari `.env`).

## Struktur proyek

```
core/       geometry, color, event, layout   (TANPA dependensi platform)
render/     interface Renderer + implementasi GLES 3.0 (DPI-scaled)
platform/   interface Window/Input + android/ (NativeActivity + EGL) dan desktop/
widget/     Button, Label, Image, List, TextField
cmd/rupa/   CLI terpadu (setup, doctor, devices, run, build, test, logs, clean, init)
examples/   app demo (todo, home, counter, hello)
rupa.ps1    wrapper PowerShell lintas perintah
rupa.cmd    wrapper CMD Windows
rupa.sh     wrapper shell macOS/Linux/Git Bash
```

**Aturan dependensi:** `core` dan `widget` tidak boleh meng-import `platform`. Semua akses ke OS lewat interface.

## Konfigurasi (.env)

Lihat [_.env.example](_.env.example) untuk daftar lengkap. Variabel terpenting:

| Variabel | Fungsi |
|---|---|
| `ANDROID_HOME` | Lokasi Android SDK (otomatis terdeteksi jika dikosongkan) |
| `ANDROID_NDK_HOME` | Lokasi NDK (otomatis memilih NDK terbaru di SDK jika dikosongkan) |
| `ANDROID_MIN_SDK` / `ANDROID_TARGET_SDK` | Level API Android |
| `APP_ID` / `APP_NAME` | Package name dan label aplikasi |
| `ANDROID_ABIS` | ABI yang dibuild (`arm64-v8a,x86_64`, ...) |
| `ADB_DEVICE` | Serial perangkat target (kosongkan untuk deteksi otomatis / MuMu) |
| `DEV_BACKEND` | `desktop` atau `android` |
| `KEYSTORE_PATH` | Path keystore release (opsional; debug memakai `keys/debug.keystore`) |

## Arsitektur & Roadmap

- Arsitektur ringkas: [ARCHITECTURE.md](ARCHITECTURE.md)
- Roadmap milestone v1: [ROADMAP.md](ROADMAP.md)

## Kontribusi

Belum dibuka. Proyek ini masih tahap eksplorasi pribadi.

## Lisensi

TBD (pertimbangkan MIT atau BSD-3-Clause).
