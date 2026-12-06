package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func runApp(cfg envConfig, args []string) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	backend := fs.String("backend", cfg.DevBackend, "Target backend: desktop or android")
	abis := fs.String("abis", cfg.ABIs, "Android ABIs when running on android backend")
	device := fs.String("device", cfg.ADBDevice, "Target ADB device serial")
	appID := fs.String("app-id", cfg.AppID, "Override Android application ID")
	appName := fs.String("name", cfg.AppName, "Override Android application label")

	ordered := reorderFlags(args, map[string]bool{})
	if err := fs.Parse(ordered); err != nil {
		return 2
	}

	cfg.ADBDevice = *device
	cfg.AppID = *appID
	cfg.AppName = *appName

	pkgPath := "./examples/todo"
	positional := fs.Args()
	if len(positional) > 0 && (positional[0] == "android" || positional[0] == "desktop") {
		*backend = positional[0]
		positional = positional[1:]
	}
	if len(positional) > 0 {
		pkgPath = positional[0]
	}
	pkgPath = resolvePackageTarget(pkgPath)

	switch *backend {
	case "desktop":
		cmd := exec.Command("go", "run", pkgPath)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "gagal menjalankan %s: %v\n", pkgPath, err)
			return 1
		}
		return 0

	case "android":
		apkPath := filepath.Join("build", "app-debug.apk")
		if pkgPath != "./examples/todo" {
			apkPath = filepath.Join("build", filepath.Base(pkgPath)+"-debug.apk")
		}
		if code := buildAndroid(cfg, pkgPath, *abis, apkPath, false); code != 0 {
			return code
		}
		adbBin := findADB(cfg)
		serial, err := resolveADBDevice(cfg, adbBin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			return 1
		}
		adbArgs := []string{"-s", serial}
		installCmd := exec.Command(adbBin, append(adbArgs, "install", "-r", apkPath)...)
		installCmd.Stdout = os.Stdout
		installCmd.Stderr = os.Stderr
		if err := installCmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "adb install gagal: %v\n", err)
			return 1
		}
		_ = exec.Command(adbBin, append(adbArgs, "shell", "am", "force-stop", cfg.AppID)...).Run()
		launchCmd := exec.Command(adbBin, append(adbArgs, "shell", "am", "start", "-n", cfg.AppID+"/android.app.NativeActivity")...)
		launchCmd.Stdout = os.Stdout
		launchCmd.Stderr = os.Stderr
		if err := launchCmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "adb launch gagal: %v\n", err)
			return 1
		}
		return 0

	default:
		fmt.Fprintf(os.Stderr, "backend tidak dikenal: %s (gunakan desktop atau android)\n", *backend)
		return 2
	}
}
