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
		fmt.Printf("fw v%s\n", cliVersion)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "perintah tidak dikenal: %s\n\n", cmd)
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Println(`fw: CLI build tool untuk gofw

Penggunaan:
  fw doctor                                   Periksa kesiapan Go, Android SDK, NDK, dan adb
  fw init <dir> [--module=...] [--app-id=...] Buat kerangka aplikasi baru
  fw run [pkg] [--backend=desktop|android]    Jalankan aplikasi di desktop atau perangkat Android
  fw build desktop [pkg] [--out=...]          Kompilasi binary desktop
  fw build android [pkg] [--abis=...]         Kompilasi shared library NDK & paketkan APK debug
  fw version                                  Tampilkan versi CLI`)
}
