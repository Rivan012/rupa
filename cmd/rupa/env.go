package main

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

type envConfig struct {
	AndroidHome      string
	AndroidNDKHome   string
	JavaHome         string
	MinSDK           string
	TargetSDK        string
	CompileSDK       string
	ABIs             string
	AppID            string
	AppName          string
	VersionName      string
	VersionCode      string
	ADBDevice        string
	DevBackend       string
	KeystorePath     string
	KeystorePassword string
	KeyAlias         string
	KeyPassword      string
}

func loadEnvConfig(dotEnvPath string) envConfig {
	_ = loadDotEnvFile(dotEnvPath)
	androidHome := detectAndroidHome()
	ndkHome := detectAndroidNDKHome(androidHome)
	return envConfig{
		AndroidHome:      androidHome,
		AndroidNDKHome:   ndkHome,
		JavaHome:         envOr("JAVA_HOME", ""),
		MinSDK:           envOr("ANDROID_MIN_SDK", "24"),
		TargetSDK:        envOr("ANDROID_TARGET_SDK", "34"),
		CompileSDK:       envOr("ANDROID_COMPILE_SDK", "34"),
		ABIs:             envOr("ANDROID_ABIS", "arm64-v8a,x86_64"),
		AppID:            envOr("APP_ID", "dev.gofw.todo"),
		AppName:          envOr("APP_NAME", "gofw Todo"),
		VersionName:      envOr("APP_VERSION_NAME", "0.1.0"),
		VersionCode:      envOr("APP_VERSION_CODE", "1"),
		ADBDevice:        envOr("ADB_DEVICE", ""),
		DevBackend:       envOr("DEV_BACKEND", "desktop"),
		KeystorePath:     envOr("KEYSTORE_PATH", ""),
		KeystorePassword: envOr("KEYSTORE_PASSWORD", ""),
		KeyAlias:         envOr("KEY_ALIAS", ""),
		KeyPassword:      envOr("KEY_PASSWORD", ""),
	}
}

func detectAndroidHome() string {
	for _, key := range []string{"ANDROID_HOME", "ANDROID_SDK_ROOT"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" && dirExists(v) {
			return v
		}
	}
	var candidates []string
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			candidates = append(candidates, filepath.Join(local, "Android", "Sdk"))
		}
		candidates = append(candidates, `D:\android\sdk`, `C:\Android\Sdk`)
	case "darwin":
		if home != "" {
			candidates = append(candidates, filepath.Join(home, "Library", "Android", "sdk"))
		}
	default:
		if home != "" {
			candidates = append(candidates, filepath.Join(home, "Android", "Sdk"))
		}
	}
	for _, c := range candidates {
		if dirExists(c) {
			return c
		}
	}
	return envOr("ANDROID_HOME", envOr("ANDROID_SDK_ROOT", ""))
}

func detectAndroidNDKHome(androidHome string) string {
	for _, key := range []string{"ANDROID_NDK_HOME", "ANDROID_NDK_ROOT"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" && dirExists(v) {
			return v
		}
	}
	if androidHome != "" {
		ndkRoot := filepath.Join(androidHome, "ndk")
		if entries, err := os.ReadDir(ndkRoot); err == nil {
			var versions []string
			for _, e := range entries {
				if e.IsDir() {
					versions = append(versions, e.Name())
				}
			}
			sort.Strings(versions)
			for i := len(versions) - 1; i >= 0; i-- {
				cand := filepath.Join(ndkRoot, versions[i])
				if dirExists(ndkPrebuiltBin(cand)) {
					return cand
				}
			}
		}
	}
	return envOr("ANDROID_NDK_HOME", envOr("ANDROID_NDK_ROOT", ""))
}

func resolvePackageTarget(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "./examples/todo"
	}
	if strings.HasPrefix(raw, ".") || strings.ContainsAny(raw, `/\`) {
		return raw
	}
	candidate := filepath.Join("examples", raw)
	if dirExists(candidate) {
		return "./" + filepath.ToSlash(candidate)
	}
	return raw
}

func discoverExamplePackages() []string {
	entries, err := os.ReadDir("examples")
	if err != nil {
		return nil
	}
	var pkgs []string
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "hello" {
			continue
		}
		dir := filepath.Join("examples", e.Name())
		if fileExists(filepath.Join(dir, "main.go")) && fileExists(filepath.Join(dir, "main_android.go")) {
			pkgs = append(pkgs, "./"+filepath.ToSlash(dir))
		}
	}
	sort.Strings(pkgs)
	return pkgs
}

func loadDotEnvFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		rawVal := strings.TrimSpace(line[eq+1:])
		rawVal = strings.Trim(rawVal, `"'`)
		expanded := os.Expand(rawVal, os.Getenv)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, expanded)
		}
	}
	return scanner.Err()
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// reorderFlags moves flag tokens ahead of positional tokens so `rupa build android --abis=...` parses cleanly with stdlib flag.
func reorderFlags(args []string, boolFlags map[string]bool) []string {
	var flags []string
	var pos []string

	for i := 0; i < len(args); i++ {
		tok := args[i]
		if tok == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(tok, "-") || tok == "-" {
			pos = append(pos, tok)
			continue
		}
		flags = append(flags, tok)
		if strings.Contains(tok, "=") {
			continue
		}
		name := strings.TrimLeft(tok, "-")
		if !boolFlags[name] && i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	return append(flags, pos...)
}
