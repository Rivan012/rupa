package main

import (
	"bufio"
	"os"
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
}

func loadEnvConfig(dotEnvPath string) envConfig {
	_ = loadDotEnvFile(dotEnvPath)
	return envConfig{
		AndroidHome:    envOr("ANDROID_HOME", ""),
		AndroidNDKHome: envOr("ANDROID_NDK_HOME", ""),
		JavaHome:       envOr("JAVA_HOME", ""),
		MinSDK:         envOr("ANDROID_MIN_SDK", "24"),
		TargetSDK:      envOr("ANDROID_TARGET_SDK", "34"),
		CompileSDK:     envOr("ANDROID_COMPILE_SDK", "34"),
		ABIs:           envOr("ANDROID_ABIS", "arm64-v8a,x86_64"),
		AppID:          envOr("APP_ID", "dev.gofw.todo"),
		AppName:        envOr("APP_NAME", "gofw Todo"),
		VersionName:    envOr("APP_VERSION_NAME", "0.1.0"),
		VersionCode:    envOr("APP_VERSION_CODE", "1"),
		ADBDevice:      envOr("ADB_DEVICE", ""),
		DevBackend:     envOr("DEV_BACKEND", "desktop"),
	}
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

// reorderFlags moves flag tokens ahead of positional tokens so `fw build android --abis=...` parses cleanly with stdlib flag.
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
