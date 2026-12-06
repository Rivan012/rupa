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
	case "doctor":
		os.Exit(runDoctor(cfg))
	case "init":
		os.Exit(runInit(subArgs))
	case "build":
		os.Exit(runBuild(cfg, subArgs))
	case "run":
		os.Exit(runApp(cfg, subArgs))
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
	fmt.Println(`rupa: CLI build tool untuk Go

Penggunaan:
  rupa doctor                                   Periksa kesiapan Go, Android SDK, NDK, dan adb
  rupa init <dir> [--module=...] [--app-id=...] Buat kerangka aplikasi baru
  rupa run android [pkg] [--abis=...]           Build, install, lalu jalankan di Android
  rupa run desktop [pkg]                        Jalankan aplikasi di desktop
  rupa run [pkg] --backend=android|desktop      Pilih backend dengan flag
  rupa build android [pkg] [--abis=...]         Build APK debug untuk Android
  rupa build desktop [pkg] [--out=...]          Kompilasi binary desktop
  rupa version                                  Tampilkan versi CLI`)
}
