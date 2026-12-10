//go:build linux || darwin

package cli

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

func TestInstallScript_InstallsFromStdin(t *testing.T) {
	repoRoot := repoRootFromPackage(t)
	releaseRoot := t.TempDir()
	version := "v0.0.1"
	assetDir := filepath.Join(releaseRoot, "releases", "download", version)
	if err := os.MkdirAll(assetDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	assetName := installerAssetName(version)
	archivePath := filepath.Join(assetDir, assetName)
	if err := writeTestTarball(archivePath, version); err != nil {
		t.Fatalf("writeTestTarball: %v", err)
	}
	writeChecksums(t, assetDir, assetName, fileSHA256(t, archivePath))

	script, err := os.ReadFile(filepath.Join(repoRoot, "install.sh"))
	if err != nil {
		t.Fatalf("read installer: %v", err)
	}

	for _, tc := range []struct {
		name, shell, userShell, status string
		args                           []string
		alias                          bool
	}{
		{name: "sh default", shell: "sh", userShell: "/bin/bash", alias: true, status: "shell function configured in"},
		{name: "bash default", shell: "bash", userShell: "/bin/bash", alias: true, status: "shell function configured in"},
		{name: "sh opt out", shell: "sh", userShell: "/bin/bash", args: []string{"-s", "--", "--no-alias"}, status: "skipped (--no-alias; shell configuration unchanged)"},
		{name: "unsupported shell", shell: "sh", userShell: "/bin/tcsh", status: "skipped (no supported shell config path"},
		{name: "explicit shell", shell: "sh", userShell: "/bin/fish", args: []string{"-s", "--", "--alias", "--shell", "bash"}, alias: true, status: "shell function configured in"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			rcFile := filepath.Join(home, ".bashrc")
			cmd := exec.Command(tc.shell, tc.args...)
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
			cmd.Stdin = strings.NewReader(string(script))
			cmd.Env = append(os.Environ(),
				"HOME="+home,
				"SHELL="+tc.userShell,
				"SAGE_INSTALL_LATEST_TAG="+version,
				"SAGE_INSTALL_BASE_URL=file://"+filepath.Join(releaseRoot, "releases", "download"),
				"SAGE_INSTALL_RC_FILE=",
			)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("install.sh failed: %v\n%s", err, out)
			}

			binary := filepath.Join(home, ".local", "bin", "sage")
			if _, err := os.Stat(binary); err != nil {
				t.Fatalf("expected sage binary: %v", err)
			}
			for _, line := range []string{
				"Installed: " + binary,
				"Verified SHA-256: " + assetName,
				"Version: sage " + version,
				"Chronicle: " + tc.status,
				"'" + binary + "' tui",
			} {
				if !strings.Contains(string(out), line) {
					t.Errorf("installer output is missing %q:\n%s", line, out)
				}
			}

			rcContents, err := os.ReadFile(rcFile)
			if tc.alias {
				if err != nil || !strings.Contains(string(rcContents), "function chronicle") {
					t.Fatalf("expected Chronicle function, got %q (%v)", rcContents, err)
				}
				if !strings.Contains(string(out), "source '"+rcFile+"'") {
					t.Errorf("expected a command to load %s:\n%s", rcFile, out)
				}
			} else if !os.IsNotExist(err) {
				t.Fatalf("expected rc file to remain absent, got %q (%v)", rcContents, err)
			}
		})
	}
}

func TestInstallScript_ChronicleAliasIsIdempotent(t *testing.T) {
	repoRoot := repoRootFromPackage(t)
	releaseRoot := t.TempDir()
	version := "v0.0.2"
	assetDir := filepath.Join(releaseRoot, "releases", "download", version)
	if err := os.MkdirAll(assetDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	assetName := installerAssetName(version)
	if err := writeTestTarball(filepath.Join(assetDir, assetName), version); err != nil {
		t.Fatalf("writeTestTarball: %v", err)
	}

	home := t.TempDir()
	binDir := filepath.Join(home, "Sage's $bin")
	rcFile := filepath.Join(home, ".bashrc")
	legacyRC := "export KEEP=1\n# >>> sage chronicle alias >>>\nchronicle() {\n  sage tui \"$@\"\n}\n# <<< sage chronicle alias <<<\n"
	if err := os.WriteFile(rcFile, []byte(legacyRC), 0o644); err != nil {
		t.Fatalf("write rc: %v", err)
	}

	for i := 0; i < 2; i++ {
		cmd := exec.Command("bash", filepath.Join(repoRoot, "install.sh"),
			"--version", version,
			"--bin-dir", binDir,
			"--alias",
			"--shell", "bash",
		)
		cmd.Env = append(os.Environ(),
			"HOME="+home,
			"SAGE_INSTALL_BASE_URL=file://"+filepath.Join(releaseRoot, "releases", "download"),
			"SAGE_INSTALL_RC_FILE="+rcFile,
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("install.sh run %d failed: %v\n%s", i+1, err, out)
		}
	}

	rcContents, err := os.ReadFile(rcFile)
	if err != nil {
		t.Fatalf("ReadFile rc: %v", err)
	}
	content := string(rcContents)
	if strings.Count(content, "# >>> sage chronicle alias >>>") != 1 {
		t.Fatalf("expected a single alias block, got:\n%s", content)
	}
	if !strings.Contains(content, "export KEEP=1") || strings.Contains(content, `sage tui "$@"`) {
		t.Fatalf("expected the legacy block to be upgraded and unrelated content preserved, got:\n%s", content)
	}

	cmd := exec.Command("bash", "-c", `. "$1"; chronicle --example "two words"`, "bash", rcFile)
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != "tui\n--example\ntwo words\n" {
		t.Fatalf("expected Chronicle to invoke the installed binary and forward arguments, got %q (%v)", out, err)
	}
}

func TestInstallScript_LegacyChronicleAliasFlagRejected(t *testing.T) {
	repoRoot := repoRootFromPackage(t)
	releaseRoot := t.TempDir()
	version := "v0.0.3"
	assetDir := filepath.Join(releaseRoot, "releases", "download", version)
	if err := os.MkdirAll(assetDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	assetName := installerAssetName(version)
	if err := writeTestTarball(filepath.Join(assetDir, assetName), version); err != nil {
		t.Fatalf("writeTestTarball: %v", err)
	}

	home := t.TempDir()
	binDir := filepath.Join(home, ".local", "bin")
	rcFile := filepath.Join(home, ".bashrc")

	cmd := exec.Command("bash", filepath.Join(repoRoot, "install.sh"),
		"--version", version,
		"--bin-dir", binDir,
		"--enable-chronicle-alias",
		"--shell", "bash",
	)
	cmd.Env = append(os.Environ(),
		"HOME="+home,
		"SAGE_INSTALL_BASE_URL=file://"+filepath.Join(releaseRoot, "releases", "download"),
		"SAGE_INSTALL_RC_FILE="+rcFile,
	)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected install.sh to reject legacy alias flag, got success\n%s", out)
	}
	if !strings.Contains(string(out), "unknown argument: --enable-chronicle-alias") {
		t.Fatalf("expected unknown-argument error for legacy alias flag, got:\n%s", out)
	}
}

func TestInstallScript_RequiresFlagValues(t *testing.T) {
	repoRoot := repoRootFromPackage(t)
	for _, flag := range []string{"--version", "--bin-dir", "--shell"} {
		cmd := exec.Command("bash", filepath.Join(repoRoot, "install.sh"), flag)
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatalf("%s without a value should fail, got:\n%s", flag, out)
		}
		if !strings.Contains(string(out), "missing value for "+flag) {
			t.Fatalf("expected a friendly error for %s, got:\n%s", flag, out)
		}
	}
}

func TestInstallScript_Uninstall(t *testing.T) {
	repoRoot := repoRootFromPackage(t)
	home := t.TempDir()
	binDir := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "sage"), []byte("binary"), 0o755); err != nil {
		t.Fatalf("write binary: %v", err)
	}

	rcFile := filepath.Join(home, ".bashrc")
	rcContent := "export KEEP=1\n\n# >>> sage chronicle alias >>>\nchronicle() {\n  sage tui \"$@\"\n}\n# <<< sage chronicle alias <<<\n"
	if err := os.WriteFile(rcFile, []byte(rcContent), 0o644); err != nil {
		t.Fatalf("write rc: %v", err)
	}

	dataDir := filepath.Join(home, ".sage")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatalf("MkdirAll data: %v", err)
	}
	sentinel := filepath.Join(dataDir, "sage.db")
	if err := os.WriteFile(sentinel, []byte("data"), 0o600); err != nil {
		t.Fatalf("write sentinel: %v", err)
	}

	run := func() string {
		cmd := exec.Command("bash", filepath.Join(repoRoot, "install.sh"),
			"--uninstall", "--bin-dir", binDir, "--shell", "bash")
		cmd.Env = append(os.Environ(),
			"HOME="+home,
			"SAGE_INSTALL_RC_FILE="+rcFile,
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("install.sh --uninstall failed: %v\n%s", err, out)
		}
		return string(out)
	}

	out := run()
	if !strings.Contains(out, "Removed the managed chronicle function") {
		t.Fatalf("expected alias removal report, got:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(binDir, "sage")); !os.IsNotExist(err) {
		t.Fatalf("expected binary to be removed, err=%v", err)
	}
	rc, err := os.ReadFile(rcFile)
	if err != nil {
		t.Fatalf("read rc: %v", err)
	}
	if strings.Contains(string(rc), "chronicle()") || strings.Contains(string(rc), "sage chronicle alias") {
		t.Fatalf("expected alias block to be removed, got:\n%s", rc)
	}
	if !strings.Contains(string(rc), "export KEEP=1") {
		t.Fatalf("expected unrelated rc content to survive, got:\n%s", rc)
	}
	if _, err := os.Stat(sentinel); err != nil {
		t.Fatalf("uninstall must not touch data: %v", err)
	}

	if out := run(); !strings.Contains(out, "Nothing to uninstall.") {
		t.Fatalf("expected idempotent second run, got:\n%s", out)
	}
}

func TestInstallScript_AliasUsesDetectedShell(t *testing.T) {
	repoRoot := repoRootFromPackage(t)
	releaseRoot := t.TempDir()
	version := "v0.0.6"
	assetDir := filepath.Join(releaseRoot, "releases", "download", version)
	if err := os.MkdirAll(assetDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := writeTestTarball(filepath.Join(assetDir, installerAssetName(version)), version); err != nil {
		t.Fatalf("writeTestTarball: %v", err)
	}

	home := t.TempDir()
	binDir := filepath.Join(home, ".local", "bin")

	cmd := exec.Command("bash", filepath.Join(repoRoot, "install.sh"),
		"--version", version,
		"--bin-dir", binDir, "--alias",
	)
	cmd.Env = append(os.Environ(),
		"HOME="+home,
		"SHELL=/bin/zsh",
		"ZDOTDIR="+home,
		"SAGE_INSTALL_BASE_URL=file://"+filepath.Join(releaseRoot, "releases", "download"),
		"SAGE_INSTALL_RC_FILE=",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("install.sh failed: %v\n%s", err, out)
	}

	zshrc, err := os.ReadFile(filepath.Join(home, ".zshrc"))
	if err != nil {
		t.Fatalf("expected alias in .zshrc: %v", err)
	}
	if !strings.Contains(string(zshrc), "function chronicle") {
		t.Fatalf("expected chronicle alias in .zshrc, got:\n%s", zshrc)
	}
	if _, err := os.Stat(filepath.Join(home, ".bashrc")); !os.IsNotExist(err) {
		t.Fatalf("did not expect .bashrc to be written, err=%v", err)
	}
}

func TestInstallScript_FishChronicle(t *testing.T) {
	fish, err := exec.LookPath("fish")
	if err != nil {
		t.Skip("fish is not installed")
	}

	home := t.TempDir()
	configHome := filepath.Join(home, `Fish's \config`)
	rcFile := filepath.Join(configHome, "fish", "config.fish")
	binDir := filepath.Join(home, `Sage's \bin`)
	if err := os.MkdirAll(filepath.Dir(rcFile), 0o755); err != nil {
		t.Fatal(err)
	}
	const existingConfig = "set -gx KEEP 1\n"
	if err := os.WriteFile(rcFile, []byte(existingConfig), 0o644); err != nil {
		t.Fatal(err)
	}

	version := "v0.0.8"
	releaseRoot := t.TempDir()
	assetDir := filepath.Join(releaseRoot, version)
	if err := os.MkdirAll(assetDir, 0o755); err != nil {
		t.Fatal(err)
	}
	assetName := installerAssetName(version)
	archivePath := filepath.Join(assetDir, assetName)
	if err := writeTestTarball(archivePath, version); err != nil {
		t.Fatal(err)
	}
	writeChecksums(t, assetDir, assetName, fileSHA256(t, archivePath))

	env := append(os.Environ(),
		"HOME="+home,
		"SHELL="+fish,
		"XDG_CONFIG_HOME="+configHome,
		"SAGE_INSTALL_BASE_URL=file://"+releaseRoot,
		"SAGE_INSTALL_RC_FILE=",
	)
	script := filepath.Join(repoRootFromPackage(t), "install.sh")
	install := exec.Command("sh", script, "--version", version, "--bin-dir", binDir)
	install.Env = env
	install.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	out, err := install.CombinedOutput()
	if err != nil {
		t.Fatalf("install.sh failed: %v\n%s", err, out)
	}

	_, sourceCommand, ok := strings.Cut(string(out), "\n  source ")
	sourcePath, _, _ := strings.Cut(sourceCommand, "\n")
	if !ok || !strings.Contains(string(out), "shell function configured in "+rcFile) ||
		!strings.Contains(string(out), "set -gx PATH ") {
		t.Fatalf("expected Fish setup instructions for %s, got:\n%s", rcFile, out)
	}
	launch := exec.Command(fish, "--no-config", "-c", "source "+sourcePath+"\nchronicle --example 'two words'")
	launch.Env = env
	if out, err := launch.CombinedOutput(); err != nil || string(out) != "tui\n--example\ntwo words\n" {
		t.Fatalf("expected Fish function to forward arguments to sage tui, got %q (%v)", out, err)
	}

	uninstall := exec.Command("sh", script, "--uninstall", "--bin-dir", binDir)
	uninstall.Env = env
	if out, err := uninstall.CombinedOutput(); err != nil {
		t.Fatalf("uninstall failed: %v\n%s", err, out)
	}
	if rc, err := os.ReadFile(rcFile); err != nil || strings.TrimSpace(string(rc)) != strings.TrimSpace(existingConfig) {
		t.Fatalf("expected only the original Fish config after uninstall, got %q (%v)", rc, err)
	}
}

func TestInstallScript_NormalizesVersionWithoutV(t *testing.T) {
	repoRoot := repoRootFromPackage(t)
	releaseRoot := t.TempDir()
	version := "v0.0.7"
	assetDir := filepath.Join(releaseRoot, "releases", "download", version)
	if err := os.MkdirAll(assetDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := writeTestTarball(filepath.Join(assetDir, installerAssetName(version)), version); err != nil {
		t.Fatalf("writeTestTarball: %v", err)
	}

	home := t.TempDir()
	binDir := filepath.Join(home, ".local", "bin")

	cmd := exec.Command("bash", filepath.Join(repoRoot, "install.sh"),
		"--version", "0.0.7",
		"--bin-dir", binDir, "--no-alias",
	)
	cmd.Env = append(os.Environ(),
		"HOME="+home,
		"SAGE_INSTALL_BASE_URL=file://"+filepath.Join(releaseRoot, "releases", "download"),
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("install.sh should normalize 0.0.7 to v0.0.7: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(binDir, "sage")); err != nil {
		t.Fatalf("expected installed binary: %v", err)
	}
}

func repoRootFromPackage(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

func installerAssetName(version string) string {
	goos := runtime.GOOS
	if goos == "darwin" {
		return "sage_" + version + "_darwin_" + installerArch() + ".tar.gz"
	}
	return "sage_" + version + "_linux_" + installerArch() + ".tar.gz"
}

func installerArch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "amd64"
	case "arm64":
		return "arm64"
	default:
		return runtime.GOARCH
	}
}

func writeChecksums(t *testing.T, assetDir, assetName, checksum string) {
	t.Helper()
	line := checksum + "  " + assetName + "\n"
	if err := os.WriteFile(filepath.Join(assetDir, "checksums.txt"), []byte(line), 0o644); err != nil {
		t.Fatalf("write checksums: %v", err)
	}
}

func fileSHA256(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestInstallScript_RejectsChecksumMismatch(t *testing.T) {
	repoRoot := repoRootFromPackage(t)
	releaseRoot := t.TempDir()
	version := "v0.0.4"
	assetDir := filepath.Join(releaseRoot, "releases", "download", version)
	if err := os.MkdirAll(assetDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	assetName := installerAssetName(version)
	if err := writeTestTarball(filepath.Join(assetDir, assetName), version); err != nil {
		t.Fatalf("writeTestTarball: %v", err)
	}
	writeChecksums(t, assetDir, assetName, strings.Repeat("0", 64))

	home := t.TempDir()
	binDir := filepath.Join(home, ".local", "bin")

	cmd := exec.Command("bash", filepath.Join(repoRoot, "install.sh"), "--version", version, "--bin-dir", binDir, "--no-alias")
	cmd.Env = append(os.Environ(),
		"HOME="+home,
		"SAGE_INSTALL_BASE_URL=file://"+filepath.Join(releaseRoot, "releases", "download"),
	)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected checksum mismatch to fail, got success:\n%s", out)
	}
	if !strings.Contains(string(out), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch error, got:\n%s", out)
	}
	if _, statErr := os.Stat(filepath.Join(binDir, "sage")); statErr == nil {
		t.Fatalf("binary must not be installed after a checksum mismatch")
	}
}

func writeTestTarball(path, version string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	gz := gzip.NewWriter(file)
	tw := tar.NewWriter(gz)

	body := []byte("#!/bin/sh\nif [ \"$1\" = version ]; then\n  echo 'sage " + version + "'\n  exit 0\nfi\nprintf '%s\\n' \"$@\"\n")
	hdr := &tar.Header{
		Name: "sage",
		Mode: 0o755,
		Size: int64(len(body)),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		_ = tw.Close()
		_ = gz.Close()
		_ = file.Close()
		return err
	}
	if _, err := tw.Write(body); err != nil {
		_ = tw.Close()
		_ = gz.Close()
		_ = file.Close()
		return err
	}

	if err := tw.Close(); err != nil {
		_ = gz.Close()
		_ = file.Close()
		return err
	}
	if err := gz.Close(); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func TestChronicleAliasBlockTemplate(t *testing.T) {
	scriptPath := filepath.Join(repoRootFromPackage(t), "install.sh")
	cmd := exec.Command("bash", "-c", `source "$1"; chronicle_alias_block /example/sage`, "bash", scriptPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("chronicle_alias_block failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), `command '/example/sage' tui "$@"`) {
		t.Fatalf("expected alias body to route to sage tui, got:\n%s", out)
	}
}
