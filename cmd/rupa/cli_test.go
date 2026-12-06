package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestReorderFlags(t *testing.T) {
	in := []string{"android", "home", "--dry-run", "--abis", "x86_64"}
	got := reorderFlags(in, map[string]bool{"dry-run": true})
	want := []string{"--dry-run", "--abis", "x86_64", "android", "home"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("reorderFlags got %v, want %v", got, want)
	}
}

func TestResolvePackageTarget(t *testing.T) {
	tmp := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmp, "examples", "home"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(tmp)

	if got := resolvePackageTarget(""); got != "./examples/todo" {
		t.Fatalf("empty target got %q, want ./examples/todo", got)
	}
	if got := resolvePackageTarget("home"); got != "./examples/home" {
		t.Fatalf("shorthand home got %q, want ./examples/home", got)
	}
	if got := resolvePackageTarget("./custom/app"); got != "./custom/app" {
		t.Fatalf("explicit path got %q, want ./custom/app", got)
	}
	if got := resolvePackageTarget("unknown"); got != "unknown" {
		t.Fatalf("unknown target got %q, want unknown", got)
	}
}

func TestParseADBDevices(t *testing.T) {
	raw := `List of devices attached
* daemon started successfully
emulator-5554          device product:a52sxq model:SM_A528B device:a52sxq transport_id:1
127.0.0.1:16384        offline
`
	devices := parseADBDevices(raw)
	if len(devices) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(devices))
	}
	if devices[0].Serial != "emulator-5554" || devices[0].State != "device" {
		t.Fatalf("unexpected first device: %+v", devices[0])
	}
	if devices[1].Serial != "127.0.0.1:16384" || devices[1].State != "offline" {
		t.Fatalf("unexpected second device: %+v", devices[1])
	}
}

func TestSanitizedJavaEnv(t *testing.T) {
	t.Setenv("JAVA_HOME", filepath.Join(t.TempDir(), "missing-jdk"))
	env := sanitizedJavaEnv()
	for _, kv := range env {
		if strings.HasPrefix(kv, "JAVA_HOME=") {
			t.Fatalf("expected invalid JAVA_HOME to be stripped, got %q", kv)
		}
	}

	validDir := t.TempDir()
	t.Setenv("JAVA_HOME", validDir)
	env = sanitizedJavaEnv()
	found := false
	for _, kv := range env {
		if kv == "JAVA_HOME="+validDir {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected valid JAVA_HOME=%s to be preserved", validDir)
	}
}

func TestRenderAndroidManifest(t *testing.T) {
	cfg := envConfig{
		AppID:       "dev.gofw.test",
		AppName:     "Test App",
		VersionName: "1.2.3",
		VersionCode: "42",
		MinSDK:      "24",
		TargetSDK:   "34",
	}
	manifest := renderAndroidManifest(cfg)
	for _, substr := range []string{
		`package="dev.gofw.test"`,
		`android:label="Test App"`,
		`android:extractNativeLibs="true"`,
		`android:theme="@android:style/Theme.DeviceDefault.NoActionBar"`,
		`android:name="android.app.NativeActivity"`,
	} {
		if !strings.Contains(manifest, substr) {
			t.Fatalf("manifest missing %q:\n%s", substr, manifest)
		}
	}
}
