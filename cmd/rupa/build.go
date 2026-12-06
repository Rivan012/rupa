package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

type abiSpec struct {
	goarch     string
	goarm      string
	clangTripl string
}

var androidABIMap = map[string]abiSpec{
	"arm64-v8a":   {goarch: "arm64", clangTripl: "aarch64-linux-android"},
	"x86_64":      {goarch: "amd64", clangTripl: "x86_64-linux-android"},
	"armeabi-v7a": {goarch: "arm", goarm: "7", clangTripl: "armv7a-linux-androideabi"},
	"x86":         {goarch: "386", clangTripl: "i686-linux-android"},
}

func runBuild(cfg envConfig, args []string) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	abis := fs.String("abis", cfg.ABIs, "Comma-separated Android ABIs")
	outPath := fs.String("out", "", "Output binary or APK path")
	pkgPath := fs.String("pkg", "./examples/todo", "Target Go package to build (or 'all')")
	appID := fs.String("app-id", cfg.AppID, "Override Android application ID")
	appName := fs.String("name", cfg.AppName, "Override Android application label")
	dryRun := fs.Bool("dry-run", false, "Print resolved build steps without invoking compilers")

	ordered := reorderFlags(args, map[string]bool{"dry-run": true})
	if err := fs.Parse(ordered); err != nil {
		return 2
	}

	cfg.AppID = *appID
	cfg.AppName = *appName

	target := "desktop"
	rest := fs.Args()
	if len(rest) > 0 {
		if rest[0] == "android" || rest[0] == "desktop" {
			target = rest[0]
			rest = rest[1:]
		}
	}
	if len(rest) > 0 {
		*pkgPath = rest[0]
	}

	if strings.EqualFold(strings.TrimSpace(*pkgPath), "all") {
		pkgs := discoverExamplePackages()
		if len(pkgs) == 0 {
			fmt.Fprintln(os.Stderr, "tidak ada paket contoh yang ditemukan di ./examples/")
			return 1
		}
		for _, p := range pkgs {
			switch target {
			case "desktop":
				if code := buildDesktop(p, "", *dryRun); code != 0 {
					return code
				}
			case "android":
				outAPK := filepath.Join("build", filepath.Base(p)+"-debug.apk")
				if code := buildAndroid(cfg, p, *abis, outAPK, *dryRun); code != 0 {
					return code
				}
			default:
				fmt.Fprintf(os.Stderr, "target build tidak dikenal: %s (gunakan desktop atau android)\n", target)
				return 2
			}
		}
		return 0
	}

	resolved := resolvePackageTarget(*pkgPath)
	switch target {
	case "desktop":
		return buildDesktop(resolved, *outPath, *dryRun)
	case "android":
		return buildAndroid(cfg, resolved, *abis, *outPath, *dryRun)
	default:
		fmt.Fprintf(os.Stderr, "target build tidak dikenal: %s (gunakan desktop atau android)\n", target)
		return 2
	}
}

func buildDesktop(pkgPath, outPath string, dryRun bool) int {
	if outPath == "" {
		ext := ""
		if runtime.GOOS == "windows" {
			ext = ".exe"
		}
		outPath = filepath.Join("build", filepath.Base(pkgPath)+ext)
	}
	if dryRun {
		fmt.Printf("[dry-run] go build -o %s %s\n", outPath, pkgPath)
		return 0
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "gagal membuat direktori build: %v\n", err)
		return 1
	}
	cmd := exec.Command("go", "build", "-o", outPath, pkgPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "build desktop gagal: %v\n", err)
		return 1
	}
	fmt.Printf("Desktop binary siap: %s\n", outPath)
	return 0
}

func buildAndroid(cfg envConfig, pkgPath, abisCSV, outAPK string, dryRun bool) int {
	if outAPK == "" {
		outAPK = filepath.Join("build", "app-debug.apk")
	}

	abiList := splitCSV(abisCSV)
	if len(abiList) == 0 {
		fmt.Fprintln(os.Stderr, "minimal satu ABI harus ditentukan lewat --abis")
		return 2
	}

	ndkBin := ndkPrebuiltBin(cfg.AndroidNDKHome)
	if !dryRun && (cfg.AndroidNDKHome == "" || !dirExists(ndkBin)) {
		fmt.Fprintf(os.Stderr, "ANDROID_NDK_HOME tidak valid (%q). Jalankan `rupa doctor` atau gunakan --dry-run.\n", cfg.AndroidNDKHome)
		return 1
	}

	stageDir := filepath.Join("build", "android")
	manifestPath := filepath.Join(stageDir, "AndroidManifest.xml")
	if !dryRun {
		if err := os.MkdirAll(stageDir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "gagal membuat folder staging: %v\n", err)
			return 1
		}
		if err := os.WriteFile(manifestPath, []byte(renderAndroidManifest(cfg)), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "gagal menulis AndroidManifest.xml: %v\n", err)
			return 1
		}
	}

	var builtLibs []string
	for _, abi := range abiList {
		spec, ok := androidABIMap[abi]
		if !ok {
			fmt.Fprintf(os.Stderr, "ABI tidak didukung: %s\n", abi)
			return 2
		}
		ccName := fmt.Sprintf("%s%s-clang", spec.clangTripl, cfg.MinSDK)
		if runtime.GOOS == "windows" {
			ccName += ".cmd"
		}
		ccPath := filepath.Join(ndkBin, ccName)
		soOut := filepath.Join(stageDir, "lib", abi, "libgofw.so")

		if dryRun {
			fmt.Printf("[dry-run] GOOS=android GOARCH=%s CC=%s go build -buildmode=c-shared -o %s %s\n",
				spec.goarch, ccPath, soOut, pkgPath)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(soOut), 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "gagal membuat folder ABI %s: %v\n", abi, err)
			return 1
		}
		cmd := exec.Command("go", "build", "-buildmode=c-shared", "-o", soOut, pkgPath)
		env := append(os.Environ(),
			"CGO_ENABLED=1",
			"GOOS=android",
			"GOARCH="+spec.goarch,
			"CC="+ccPath,
		)
		if spec.goarm != "" {
			env = append(env, "GOARM="+spec.goarm)
		}
		cmd.Env = env
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "kompilasi NDK gagal untuk ABI %s: %v\n", abi, err)
			return 1
		}
		builtLibs = append(builtLibs, soOut)
	}

	if dryRun {
		fmt.Printf("[dry-run] Paketkan manifest dan shared libs ke %s\n", outAPK)
		return 0
	}

	if err := packageAPK(cfg, stageDir, manifestPath, builtLibs, outAPK); err != nil {
		fmt.Fprintf(os.Stderr, "pemaketan APK gagal: %v\n", err)
		return 1
	}
	fmt.Printf("APK berhasil dibuat: %s\n", outAPK)
	return 0
}

func packageAPK(cfg envConfig, stageDir, manifestPath string, soFiles []string, outAPK string) error {
	buildTools := latestBuildToolsDir(cfg.AndroidHome)
	androidJar := filepath.Join(cfg.AndroidHome, "platforms", "android-"+cfg.CompileSDK, "android.jar")
	aapt2 := findBuildTool(buildTools, "aapt2")
	zipalign := findBuildTool(buildTools, "zipalign")
	apksigner := findBuildTool(buildTools, "apksigner")

	if buildTools == "" || !fileExists(aapt2) || !fileExists(androidJar) {
		return fmt.Errorf("Android SDK build-tools / platforms/android-%s belum ditemukan di %q (shared library .so sudah selesai dibuild di %s)",
			cfg.CompileSDK, cfg.AndroidHome, filepath.Join(stageDir, "lib"))
	}
	if !fileExists(zipalign) || !fileExists(apksigner) {
		return fmt.Errorf("zipalign atau apksigner tidak ditemukan di %q", buildTools)
	}

	unsignedAPK := filepath.Join(stageDir, "unsigned.apk")
	linkCmd := exec.Command(aapt2, "link",
		"-o", unsignedAPK,
		"-I", androidJar,
		"--manifest", manifestPath,
	)
	linkCmd.Stdout = os.Stdout
	linkCmd.Stderr = os.Stderr
	if err := linkCmd.Run(); err != nil {
		return fmt.Errorf("aapt2 link: %w", err)
	}

	unalignedAPK := filepath.Join(stageDir, "unaligned.apk")
	if err := appendLibsToZip(unsignedAPK, stageDir, soFiles, unalignedAPK); err != nil {
		return err
	}

	alignedAPK := filepath.Join(stageDir, "aligned.apk")
	alignCmd := exec.Command(zipalign, "-f", "-p", "4", unalignedAPK, alignedAPK)
	alignCmd.Stdout = os.Stdout
	alignCmd.Stderr = os.Stderr
	if err := alignCmd.Run(); err != nil {
		return fmt.Errorf("zipalign: %w", err)
	}

	ksPath, ksPass, ksAlias, keyPass, err := ensureSigningConfig(cfg)
	if err != nil {
		return fmt.Errorf("signing config: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(outAPK), 0o755); err != nil {
		return err
	}
	signArgs := []string{
		"sign",
		"--ks", ksPath,
		"--ks-pass", "pass:" + ksPass,
		"--ks-key-alias", ksAlias,
		"--key-pass", "pass:" + keyPass,
		"--out", outAPK,
		alignedAPK,
	}
	signCmd := runBatchOrExec(apksigner, signArgs, sanitizedJavaEnv())
	signCmd.Stdout = os.Stdout
	signCmd.Stderr = os.Stderr
	if err := signCmd.Run(); err != nil {
		return fmt.Errorf("apksigner: %w", err)
	}
	return nil
}

func appendLibsToZip(baseAPK, stageDir string, soFiles []string, dstAPK string) error {
	zr, err := zip.OpenReader(baseAPK)
	if err != nil {
		return err
	}
	defer zr.Close()

	if err := os.MkdirAll(filepath.Dir(dstAPK), 0o755); err != nil {
		return err
	}
	outFile, err := os.Create(dstAPK)
	if err != nil {
		return err
	}
	defer outFile.Close()

	zw := zip.NewWriter(outFile)
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			_ = zw.Close()
			return err
		}
		hdr := f.FileHeader
		w, err := zw.CreateHeader(&hdr)
		if err != nil {
			_ = rc.Close()
			_ = zw.Close()
			return err
		}
		_, copyErr := io.Copy(w, rc)
		_ = rc.Close()
		if copyErr != nil {
			_ = zw.Close()
			return copyErr
		}
	}

	for _, soPath := range soFiles {
		rel, err := filepath.Rel(stageDir, soPath)
		if err != nil {
			_ = zw.Close()
			return err
		}
		zipName := filepath.ToSlash(rel)
		hdr := &zip.FileHeader{
			Name:   zipName,
			Method: zip.Store,
		}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			_ = zw.Close()
			return err
		}
		sf, err := os.Open(soPath)
		if err != nil {
			_ = zw.Close()
			return err
		}
		_, copyErr := io.Copy(w, sf)
		_ = sf.Close()
		if copyErr != nil {
			_ = zw.Close()
			return copyErr
		}
	}
	return zw.Close()
}

func latestBuildToolsDir(sdkHome string) string {
	if sdkHome == "" {
		return ""
	}
	root := filepath.Join(sdkHome, "build-tools")
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) == 0 {
		return ""
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return filepath.Join(root, names[len(names)-1])
}

func findBuildTool(dir, name string) string {
	if dir == "" {
		return ""
	}
	candidates := []string{name}
	if runtime.GOOS == "windows" {
		candidates = []string{name + ".exe", name + ".bat", name}
	}
	for _, cand := range candidates {
		p := filepath.Join(dir, cand)
		if fileExists(p) {
			return p
		}
	}
	return filepath.Join(dir, candidates[0])
}

func sanitizedJavaEnv() []string {
	env := os.Environ()
	out := make([]string, 0, len(env))
	for _, kv := range env {
		if strings.HasPrefix(kv, "JAVA_HOME=") {
			val := strings.TrimPrefix(kv, "JAVA_HOME=")
			if !dirExists(val) {
				continue
			}
		}
		out = append(out, kv)
	}
	return out
}

func ensureSigningConfig(cfg envConfig) (keystorePath, storePass, alias, keyPass string, err error) {
	if cfg.KeystorePath != "" && fileExists(cfg.KeystorePath) &&
		cfg.KeystorePassword != "" && cfg.KeyAlias != "" && cfg.KeyPassword != "" {
		return cfg.KeystorePath, cfg.KeystorePassword, cfg.KeyAlias, cfg.KeyPassword, nil
	}

	debugKS := filepath.Join("keys", "debug.keystore")
	const (
		debugPass  = "android"
		debugAlias = "androiddebugkey"
	)
	if !fileExists(debugKS) {
		keytool := findKeytool(cfg)
		if keytool == "" {
			return "", "", "", "", fmt.Errorf("keytool tidak ditemukan di PATH atau JAVA_HOME; pasang JDK 17 terlebih dahulu")
		}
		if mkErr := os.MkdirAll(filepath.Dir(debugKS), 0o755); mkErr != nil {
			return "", "", "", "", mkErr
		}
		cmd := exec.Command(keytool,
			"-genkeypair", "-v",
			"-keystore", debugKS,
			"-storepass", debugPass,
			"-alias", debugAlias,
			"-keypass", debugPass,
			"-keyalg", "RSA",
			"-keysize", "2048",
			"-validity", "10000",
			"-dname", "CN=Android Debug,O=Android,C=US",
		)
		cmd.Env = sanitizedJavaEnv()
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if runErr := cmd.Run(); runErr != nil {
			return "", "", "", "", fmt.Errorf("gagal membuat debug keystore dengan keytool: %w", runErr)
		}
	}
	return debugKS, debugPass, debugAlias, debugPass, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func splitCSV(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func renderAndroidManifest(cfg envConfig) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/res/android"
    package="%s"
    android:versionCode="%s"
    android:versionName="%s">

    <uses-sdk android:minSdkVersion="%s" android:targetSdkVersion="%s" />
    <uses-feature android:glEsVersion="0x00030000" android:required="true" />

    <application
        android:label="%s"
        android:hasCode="false"
        android:extractNativeLibs="true">
        <activity
            android:name="android.app.NativeActivity"
            android:theme="@android:style/Theme.DeviceDefault.NoActionBar"
            android:configChanges="orientation|screenSize|screenLayout|smallestScreenSize|keyboard|keyboardHidden"
            android:exported="true">
            <meta-data android:name="android.app.lib_name" android:value="gofw" />
            <intent-filter>
                <action android:name="android.intent.action.MAIN" />
                <category android:name="android.intent.category.LAUNCHER" />
            </intent-filter>
        </activity>
    </application>
</manifest>
`, cfg.AppID, cfg.VersionCode, cfg.VersionName, cfg.MinSDK, cfg.TargetSDK, cfg.AppName)
}
