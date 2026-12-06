package main

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type adbDevice struct {
	Serial      string
	State       string
	Description string
}

var mumuEndpoints = []string{"127.0.0.1:16384", "127.0.0.1:7555"}

func findADB(cfg envConfig) string {
	if p, err := exec.LookPath("adb"); err == nil {
		return p
	}
	if cfg.AndroidHome != "" {
		name := "adb"
		if runtime.GOOS == "windows" {
			name = "adb.exe"
		}
		cand := filepath.Join(cfg.AndroidHome, "platform-tools", name)
		if fileExists(cand) {
			return cand
		}
	}
	return "adb"
}

func findSDKManager(cfg envConfig) string {
	if cfg.AndroidHome != "" {
		dirs := []string{
			filepath.Join(cfg.AndroidHome, "cmdline-tools", "latest", "bin"),
			filepath.Join(cfg.AndroidHome, "cmdline-tools", "cmdline-tools", "bin"),
			filepath.Join(cfg.AndroidHome, "tools", "bin"),
		}
		for _, dir := range dirs {
			cand := findBuildTool(dir, "sdkmanager")
			if fileExists(cand) {
				return cand
			}
		}
	}
	if p, err := exec.LookPath("sdkmanager"); err == nil {
		return p
	}
	return ""
}

func findKeytool(cfg envConfig) string {
	if p, err := exec.LookPath("keytool"); err == nil {
		return p
	}
	if cfg.JavaHome != "" && dirExists(cfg.JavaHome) {
		name := "keytool"
		if runtime.GOOS == "windows" {
			name = "keytool.exe"
		}
		cand := filepath.Join(cfg.JavaHome, "bin", name)
		if fileExists(cand) {
			return cand
		}
	}
	return ""
}

func runBatchOrExec(bin string, args []string, env []string) *exec.Cmd {
	var cmd *exec.Cmd
	ext := strings.ToLower(filepath.Ext(bin))
	if runtime.GOOS == "windows" && (ext == ".bat" || ext == ".cmd") {
		cmd = exec.Command("cmd", append([]string{"/c", bin}, args...)...)
	} else {
		cmd = exec.Command(bin, args...)
	}
	if env != nil {
		cmd.Env = env
	}
	return cmd
}

func listADBDevices(adbBin string) ([]adbDevice, error) {
	out, err := exec.Command(adbBin, "devices", "-l").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("adb devices gagal: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return parseADBDevices(string(out)), nil
}

func parseADBDevices(output string) []adbDevice {
	var list []adbDevice
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "List of devices") || strings.HasPrefix(line, "*") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		desc := ""
		if len(fields) > 2 {
			desc = strings.Join(fields[2:], " ")
		}
		list = append(list, adbDevice{
			Serial:      fields[0],
			State:       fields[1],
			Description: desc,
		})
	}
	return list
}

func connectMuMu(adbBin string) []string {
	var connected []string
	for _, endpoint := range mumuEndpoints {
		out, err := exec.Command(adbBin, "connect", endpoint).CombinedOutput()
		text := strings.ToLower(string(out))
		if err == nil && (strings.Contains(text, "connected to") || strings.Contains(text, "already connected")) {
			connected = append(connected, endpoint)
		}
	}
	return connected
}

func resolveADBDevice(cfg envConfig, adbBin string) (string, error) {
	devices, err := listADBDevices(adbBin)
	if err != nil {
		return "", err
	}
	if serial, ok := pickOnlineDevice(devices, cfg.ADBDevice); ok {
		return serial, nil
	}

	_ = connectMuMu(adbBin)
	devices, err = listADBDevices(adbBin)
	if err != nil {
		return "", err
	}
	if serial, ok := pickOnlineDevice(devices, cfg.ADBDevice); ok {
		return serial, nil
	}

	return "", errors.New("tidak ada perangkat Android/MuMu yang terhubung. Pastikan MuMu Player berjalan atau USB debugging aktif, lalu cek `rupa devices`")
}

func pickOnlineDevice(devices []adbDevice, preferred string) (string, bool) {
	var firstOnline string
	for _, d := range devices {
		if d.State != "device" {
			continue
		}
		if preferred != "" && d.Serial == preferred {
			return d.Serial, true
		}
		if firstOnline == "" {
			firstOnline = d.Serial
		}
	}
	if firstOnline != "" {
		if preferred != "" {
			fmt.Printf("Catatan: ADB_DEVICE=%s tidak online, menggunakan %s.\n", preferred, firstOnline)
		}
		return firstOnline, true
	}
	return "", false
}
