package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
)

func runApp(cfg envConfig, args []string) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	backend := fs.String("backend", cfg.DevBackend, "Target backend: desktop or android")
	abis := fs.String("abis", cfg.ABIs, "Android ABIs when running on android backend")

	ordered := reorderFlags(args, map[string]bool{})
	if err := fs.Parse(ordered); err != nil {
		return 2
	}

	pkgPath := "./examples/todo"
	positional := fs.Args()
	if len(positional) > 0 && (positional[0] == "android" || positional[0] == "desktop") {
		*backend = positional[0]
		positional = positional[1:]
	}
	if len(positional) > 0 {
		pkgPath = positional[0]
	}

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
		apkPath := "build/app-debug.apk"
		if code := buildAndroid(cfg, pkgPath, *abis, apkPath, false); code != 0 {
			return code
		}
		adbArgs := []string{}
		if cfg.ADBDevice != "" {
			adbArgs = append(adbArgs, "-s", cfg.ADBDevice)
		}
		installCmd := exec.Command("adb", append(adbArgs, "install", "-r", apkPath)...)
		installCmd.Stdout = os.Stdout
		installCmd.Stderr = os.Stderr
		if err := installCmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "adb install gagal: %v\n", err)
			return 1
		}
		launchCmd := exec.Command("adb", append(adbArgs, "shell", "monkey", "-p", cfg.AppID, "-c", "android.intent.category.LAUNCHER", "1")...)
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
