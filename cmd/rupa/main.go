package main

import (
	"fmt"
	"os"
)

const cliVersion = "0.1.0"

func main() {
	cfg := loadEnvConfig(".env")
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(0)
	}

	cmd := os.Args[1]
	subArgs := os.Args[2:]

	switch cmd {
	case "setup", "install", "deps":
		os.Exit(runSetup(cfg, subArgs))
	case "doctor":
		os.Exit(runDoctor(cfg))
	case "devices":
		os.Exit(runDevices(cfg, subArgs))
	case "init":
		os.Exit(runInit(subArgs))
	case "build":
		os.Exit(runBuild(cfg, subArgs))
	case "run":
		os.Exit(runApp(cfg, subArgs))
	case "test":
		os.Exit(runTest(subArgs))
	case "logs":
		os.Exit(runLogs(cfg, subArgs))
	case "clean":
		os.Exit(runClean(subArgs))
	case "version", "--version", "-v":
		fmt.Printf("rupa v%s\n", cliVersion)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "perintah tidak dikenal: %s\n\n", cmd)
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Println(`rupa: CLI terpadu untuk build, dependensi, dan deployment Rupa

Penggunaan:
  rupa setup [--tidy] [--connect-mumu]           Siapkan .env, unduh dependensi Go, cek SDK/NDK, keystore, & pasang CLI global
  rupa doctor                                    Periksa kesiapan Go, Android SDK/NDK, build-tools, keytool, & adb
  rupa devices [--connect-mumu]                  Daftar perangkat Android/MuMu yang terhubung
  rupa run android [todo|home|counter|pkg]       Build, install, lalu jalankan di Android/MuMu
  rupa run desktop [todo|home|counter|pkg]       Jalankan aplikasi di desktop
  rupa build android [all|todo|home|counter|pkg] Build APK (aligned & signed) untuk Android
  rupa build desktop [all|todo|home|counter|pkg] Kompilasi binary desktop
  rupa test [flags/pkg...]                       Jalankan seluruh unit test proyek
  rupa logs [--clear] [--device=...]             Tampilkan logcat aplikasi (tag rupa/AndroidRuntime)
  rupa clean                                     Hapus folder build/ dan dist/
  rupa init <dir> [--module=...] [--app-id=...]  Buat kerangka aplikasi baru (desktop + Android)
  rupa version                                   Tampilkan versi CLI

Alias: 'rupa install' dan 'rupa deps' menjalankan 'rupa setup'.`)
}
