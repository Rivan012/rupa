package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func runSetup(cfg envConfig, args []string) int {
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	dryRun := fs.Bool("dry-run", false, "Print planned setup steps without modifying anything")
	skipAndroid := fs.Bool("skip-android", false, "Skip Android SDK, NDK, and keystore setup")
	skipCLI := fs.Bool("skip-cli", false, "Skip installing global rupa CLI via go install")
	tidy := fs.Bool("tidy", false, "Also run go mod tidy after downloading dependencies")
	connectMu := fs.Bool("connect-mumu", false, "Attempt adb connect to standard MuMu Player ports")

	ordered := reorderFlags(args, map[string]bool{
		"dry-run":      true,
		"skip-android": true,
		"skip-cli":     true,
		"tidy":         true,
		"connect-mumu": true,
	})
	if err := fs.Parse(ordered); err != nil {
		return 2
	}

	fmt.Println("rupa setup")

	if err := bootstrapDotEnv(cfg, *dryRun); err != nil {
		fmt.Fprintf(os.Stderr, "  [WARN] bootstrap .env: %v\n", err)
	}

	if err := installGoDeps(*tidy, *dryRun); err != nil {
		fmt.Fprintf(os.Stderr, "  [FAIL] dependensi Go gagal: %v\n", err)
		return 1
	}

	failures := 0
	if !*skipAndroid {
		if err := ensureAndroidDeps(&cfg, *dryRun); err != nil {
			fmt.Fprintf(os.Stderr, "  [WARN] Android toolchain: %v\n", err)
			failures++
		}
		if *dryRun {
			fmt.Println("  [dry-run] Periksa / buat debug keystore di keys/debug.keystore")
		} else {
			ksPath, _, _, _, err := ensureSigningConfig(cfg)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  [WARN] keystore signing: %v\n", err)
				failures++
			} else {
				fmt.Printf("  [OK] Signing keystore siap: %s\n", ksPath)
			}
		}
	}

	if !*skipCLI && dirExists(filepath.Join("cmd", "rupa")) {
		if *dryRun {
			fmt.Println("  [dry-run] go install ./cmd/rupa")
		} else {
			cmd := exec.Command("go", "install", "./cmd/rupa")
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				fmt.Fprintf(os.Stderr, "  [WARN] go install ./cmd/rupa gagal: %v\n", err)
				failures++
			} else {
				fmt.Println("  [OK] CLI global `rupa` terpasang (go install ./cmd/rupa)")
			}
		}
	}

	if *connectMu {
		adbBin := findADB(cfg)
		if *dryRun {
			fmt.Printf("  [dry-run] %s connect %s\n", adbBin, strings.Join(mumuEndpoints, ", "))
		} else {
			connected := connectMuMu(adbBin)
			if len(connected) > 0 {
				fmt.Printf("  [OK] MuMu terhubung: %s\n", strings.Join(connected, ", "))
			} else {
				fmt.Println("  [INFO] Tidak ada port MuMu baru yang merespons (cek `rupa devices`)")
			}
		}
	}

	if failures > 0 {
		fmt.Printf("\nSetup selesai dengan %d catatan. Jalankan `rupa doctor` untuk detail.\n", failures)
		return 1
	}
	fmt.Println("\nSemua dependensi siap! Coba jalankan `rupa doctor` atau `rupa run android`.")
	return 0
}

func bootstrapDotEnv(cfg envConfig, dryRun bool) error {
	if fileExists(".env") {
		fmt.Println("  [OK] File .env sudah ada")
		return nil
	}
	var src string
	for _, cand := range []string{"_.env.example", ".env.example"} {
		if fileExists(cand) {
			src = cand
			break
		}
	}
	if src == "" {
		return nil
	}
	if dryRun {
		fmt.Printf("  [dry-run] Salin %s -> .env\n", src)
		return nil
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	content := customizeDotEnv(string(raw), cfg)
	if err := os.WriteFile(".env", []byte(content), 0o644); err != nil {
		return err
	}
	fmt.Printf("  [OK] File .env dibuat dari %s\n", src)
	return nil
}

func customizeDotEnv(content string, cfg envConfig) string {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "ANDROID_HOME=") && cfg.AndroidHome != "":
			lines[i] = "ANDROID_HOME=" + filepath.ToSlash(cfg.AndroidHome)
		case strings.HasPrefix(trimmed, "ANDROID_NDK_HOME=") && cfg.AndroidNDKHome != "":
			lines[i] = "ANDROID_NDK_HOME=" + filepath.ToSlash(cfg.AndroidNDKHome)
		case strings.HasPrefix(trimmed, "JAVA_HOME=") && cfg.JavaHome != "" && dirExists(cfg.JavaHome):
			lines[i] = "JAVA_HOME=" + filepath.ToSlash(cfg.JavaHome)
		}
	}
	return strings.Join(lines, "\n")
}

func installGoDeps(tidy, dryRun bool) error {
	if !fileExists("go.mod") {
		fmt.Println("  [INFO] go.mod tidak ditemukan, melewati go mod download")
		return nil
	}
	if dryRun {
		fmt.Println("  [dry-run] go mod download")
		if tidy {
			fmt.Println("  [dry-run] go mod tidy")
		}
		return nil
	}
	dl := exec.Command("go", "mod", "download")
	dl.Stdout = os.Stdout
	dl.Stderr = os.Stderr
	if err := dl.Run(); err != nil {
		return err
	}
	fmt.Println("  [OK] Dependensi Go terunduh (go mod download)")
	if tidy {
		td := exec.Command("go", "mod", "tidy")
		td.Stdout = os.Stdout
		td.Stderr = os.Stderr
		if err := td.Run(); err != nil {
			return err
		}
		fmt.Println("  [OK] go mod tidy selesai")
	}
	return nil
}

func ensureAndroidDeps(cfg *envConfig, dryRun bool) error {
	var missing []string
	if cfg.AndroidHome == "" || !dirExists(cfg.AndroidHome) {
		printAndroidInstallHelp(cfg.CompileSDK)
		return fmt.Errorf("ANDROID_HOME belum ditemukan (%q)", cfg.AndroidHome)
	}

	platformDir := filepath.Join(cfg.AndroidHome, "platforms", "android-"+cfg.CompileSDK)
	if !dirExists(platformDir) {
		missing = append(missing, "platforms;android-"+cfg.CompileSDK)
	}

	bt := latestBuildToolsDir(cfg.AndroidHome)
	if bt == "" || !fileExists(findBuildTool(bt, "aapt2")) || !fileExists(findBuildTool(bt, "zipalign")) || !fileExists(findBuildTool(bt, "apksigner")) {
		missing = append(missing, "build-tools;"+cfg.CompileSDK+".0.0")
	}

	adbPath := findADB(*cfg)
	if _, err := exec.LookPath(adbPath); err != nil && !fileExists(adbPath) {
		missing = append(missing, "platform-tools")
	}

	if cfg.AndroidNDKHome == "" || !dirExists(ndkPrebuiltBin(cfg.AndroidNDKHome)) {
		missing = append(missing, "ndk;26.3.11579264")
	}

	if len(missing) == 0 {
		fmt.Println("  [OK] Komponen Android SDK & NDK lengkap")
		return nil
	}

	sdkMgr := findSDKManager(*cfg)
	if sdkMgr == "" {
		printAndroidInstallHelp(cfg.CompileSDK)
		return fmt.Errorf("komponen Android belum lengkap (%s) dan sdkmanager tidak ditemukan", strings.Join(missing, ", "))
	}

	if dryRun {
		fmt.Printf("  [dry-run] %s --sdk_root=%s %s\n", sdkMgr, cfg.AndroidHome, strings.Join(missing, " "))
		return nil
	}

	fmt.Printf("  [INFO] Menginstal paket Android SDK: %s\n", strings.Join(missing, ", "))
	args := append([]string{"--sdk_root=" + cfg.AndroidHome}, missing...)
	cmd := runBatchOrExec(sdkMgr, args, sanitizedJavaEnv())
	cmd.Stdin = strings.NewReader(strings.Repeat("y\n", 16))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("sdkmanager gagal: %w", err)
	}

	// Refresh auto-detected NDK path in case sdkmanager just installed it.
	cfg.AndroidNDKHome = detectAndroidNDKHome(cfg.AndroidHome)
	fmt.Println("  [OK] Paket Android SDK berhasil dipasang")
	return nil
}

func printAndroidInstallHelp(compileSDK string) {
	fmt.Println("  Petunjuk instalasi toolchain Android:")
	switch runtime.GOOS {
	case "windows":
		fmt.Println("    - Pasang Android Studio / Command-line Tools, atau via winget:")
		fmt.Println("      winget install Google.AndroidStudio")
		fmt.Println("    - Lalu pasang komponen via sdkmanager:")
	case "darwin":
		fmt.Println("    - Pasang Android Command-line Tools via Homebrew:")
		fmt.Println("      brew install --cask android-commandlinetools")
		fmt.Println("    - Lalu pasang komponen via sdkmanager:")
	default:
		fmt.Println("    - Pasang Android SDK Command-line Tools & JDK 17 (apt/dnf), lalu:")
	}
	fmt.Printf("      sdkmanager \"platforms;android-%s\" \"build-tools;%s.0.0\" \"platform-tools\" \"ndk;26.3.11579264\"\n", compileSDK, compileSDK)
}
