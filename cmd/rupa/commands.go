package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func runDevices(cfg envConfig, args []string) int {
	fs := flag.NewFlagSet("devices", flag.ContinueOnError)
	connectMu := fs.Bool("connect-mumu", false, "Try connecting to default MuMu Player ADB ports")

	ordered := reorderFlags(args, map[string]bool{"connect-mumu": true})
	if err := fs.Parse(ordered); err != nil {
		return 2
	}

	adbBin := findADB(cfg)
	if *connectMu {
		if connected := connectMuMu(adbBin); len(connected) > 0 {
			fmt.Printf("MuMu terhubung: %s\n", strings.Join(connected, ", "))
		}
	}

	devices, err := listADBDevices(adbBin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return 1
	}
	if len(devices) == 0 {
		fmt.Println("Tidak ada perangkat Android terhubung. Coba `rupa devices --connect-mumu` atau aktifkan emulator/USB debugging.")
		return 0
	}

	fmt.Println("Perangkat Android terhubung:")
	for _, d := range devices {
		if d.Description != "" {
			fmt.Printf("  %-20s %-10s %s\n", d.Serial, d.State, d.Description)
		} else {
			fmt.Printf("  %-20s %s\n", d.Serial, d.State)
		}
	}
	return 0
}

func runTest(args []string) int {
	hasPkgArg := false
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			hasPkgArg = true
			break
		}
	}

	testArgs := []string{"test"}
	testArgs = append(testArgs, args...)
	if !hasPkgArg {
		targets := []string{
			"./core/...",
			"./widget/...",
			"./platform/...",
			"./render/...",
			"./cmd/...",
		}
		targets = append(targets, discoverExamplePackages()...)
		testArgs = append(testArgs, targets...)
	}

	cmd := exec.Command("go", testArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		return 1
	}
	return 0
}

func runLogs(cfg envConfig, args []string) int {
	fs := flag.NewFlagSet("logs", flag.ContinueOnError)
	clearLogs := fs.Bool("clear", false, "Clear logcat buffer before streaming")
	clearShort := fs.Bool("c", false, "Clear logcat buffer before streaming")
	device := fs.String("device", cfg.ADBDevice, "Target ADB device serial")

	ordered := reorderFlags(args, map[string]bool{"clear": true, "c": true})
	if err := fs.Parse(ordered); err != nil {
		return 2
	}

	cfg.ADBDevice = *device
	adbBin := findADB(cfg)
	serial, err := resolveADBDevice(cfg, adbBin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return 1
	}

	if *clearLogs || *clearShort {
		clearCmd := exec.Command(adbBin, "-s", serial, "logcat", "-c")
		clearCmd.Stdout = os.Stdout
		clearCmd.Stderr = os.Stderr
		_ = clearCmd.Run()
	}

	logArgs := []string{"-s", serial, "logcat", "-s", "rupa:V", "gofw:V", "GoLog:V", "AndroidRuntime:E", "libc:F", "DEBUG:F"}
	logArgs = append(logArgs, fs.Args()...)
	cmd := exec.Command(adbBin, logArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "adb logcat berhenti: %v\n", err)
		return 1
	}
	return 0
}

func runClean(args []string) int {
	fs := flag.NewFlagSet("clean", flag.ContinueOnError)
	dryRun := fs.Bool("dry-run", false, "Print directories that would be removed without deleting them")

	ordered := reorderFlags(args, map[string]bool{"dry-run": true})
	if err := fs.Parse(ordered); err != nil {
		return 2
	}

	dirs := []string{"build", "dist"}
	for _, d := range dirs {
		if !dirExists(d) {
			continue
		}
		if *dryRun {
			fmt.Printf("[dry-run] hapus %s/\n", d)
			continue
		}
		if err := os.RemoveAll(d); err != nil {
			fmt.Fprintf(os.Stderr, "gagal menghapus %s: %v\n", d, err)
			return 1
		}
		fmt.Printf("Dihapus: %s/\n", d)
	}
	return 0
}
