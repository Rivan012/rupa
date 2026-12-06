package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func runDoctor(cfg envConfig) int {
	fmt.Println("rupa doctor")
	failures := 0

	if out, err := exec.Command("go", "version").CombinedOutput(); err == nil {
		fmt.Printf("  [OK] Go: %s\n", strings.TrimSpace(string(out)))
	} else {
		fmt.Println("  [FAIL] Go toolchain tidak ditemukan di PATH")
		failures++
	}

	if cfg.AndroidHome != "" && dirExists(cfg.AndroidHome) {
		fmt.Printf("  [OK] ANDROID_HOME: %s\n", cfg.AndroidHome)
	} else {
		fmt.Printf("  [WARN] ANDROID_HOME belum valid (%q)\n", cfg.AndroidHome)
		failures++
	}

	if cfg.AndroidNDKHome != "" && dirExists(cfg.AndroidNDKHome) {
		clangDir := ndkPrebuiltBin(cfg.AndroidNDKHome)
		if clangDir != "" && dirExists(clangDir) {
			fmt.Printf("  [OK] ANDROID_NDK_HOME: %s (llvm toolchain ditemukan)\n", cfg.AndroidNDKHome)
		} else {
			fmt.Printf("  [WARN] ANDROID_NDK_HOME ada tetapi prebuilt llvm tidak ditemukan di %s\n", cfg.AndroidNDKHome)
			failures++
		}
	} else {
		fmt.Printf("  [WARN] ANDROID_NDK_HOME belum valid (%q)\n", cfg.AndroidNDKHome)
		failures++
	}

	adbBin := findADB(cfg)
	if out, err := exec.Command(adbBin, "version").CombinedOutput(); err == nil {
		firstLine := strings.SplitN(strings.TrimSpace(string(out)), "\n", 2)[0]
		fmt.Printf("  [OK] adb: %s\n", firstLine)
		if devices, devErr := listADBDevices(adbBin); devErr == nil {
			online := 0
			for _, d := range devices {
				if d.State == "device" {
					online++
				}
			}
			fmt.Printf("  [OK] Perangkat Android online: %d\n", online)
		}
	} else {
		fmt.Println("  [WARN] adb tidak ditemukan di PATH atau platform-tools")
	}

	buildTools := latestBuildToolsDir(cfg.AndroidHome)
	if buildTools != "" && fileExists(findBuildTool(buildTools, "aapt2")) && fileExists(findBuildTool(buildTools, "zipalign")) && fileExists(findBuildTool(buildTools, "apksigner")) {
		fmt.Printf("  [OK] build-tools (aapt2, zipalign, apksigner): %s\n", buildTools)
	} else {
		fmt.Printf("  [WARN] aapt2/zipalign/apksigner tidak lengkap di %s\n", cfg.AndroidHome)
		failures++
	}

	if sdkMgr := findSDKManager(cfg); sdkMgr != "" {
		fmt.Printf("  [OK] sdkmanager: %s\n", sdkMgr)
	} else {
		fmt.Println("  [INFO] sdkmanager tidak ditemukan (hanya dibutuhkan untuk `rupa setup` mengunduh komponen SDK)")
	}

	if kt := findKeytool(cfg); kt != "" {
		fmt.Printf("  [OK] keytool: %s\n", kt)
	} else {
		fmt.Println("  [WARN] keytool tidak ditemukan di PATH atau JAVA_HOME (dibutuhkan untuk auto debug keystore)")
	}

	if fileExists(filepath.Join("keys", "debug.keystore")) {
		fmt.Println("  [OK] Debug keystore: keys/debug.keystore")
	} else {
		fmt.Println("  [INFO] Debug keystore belum dibuat (akan dibuat otomatis oleh `rupa setup` / `rupa build android`)")
	}

	if failures > 0 {
		fmt.Printf("\nSelesai dengan %d catatan konfigurasi. Periksa file .env untuk build Android.\n", failures)
		return 1
	}
	fmt.Println("\nSemua prasyarat utama siap.")
	return 0
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func ndkPrebuiltBin(ndkHome string) string {
	var hostTag string
	switch runtime.GOOS {
	case "windows":
		hostTag = "windows-x86_64"
	case "darwin":
		hostTag = "darwin-x86_64"
	default:
		hostTag = "linux-x86_64"
	}
	candidate := filepath.Join(ndkHome, "toolchains", "llvm", "prebuilt", hostTag, "bin")
	if dirExists(candidate) {
		return candidate
	}
	if runtime.GOOS == "darwin" {
		armCandidate := filepath.Join(ndkHome, "toolchains", "llvm", "prebuilt", "darwin-aarch64", "bin")
		if dirExists(armCandidate) {
			return armCandidate
		}
	}
	return candidate
}
