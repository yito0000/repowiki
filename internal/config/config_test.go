package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".repowiki"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".repowiki", "config.yaml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestLoad_Missing(t *testing.T) {
	cfg, warns, err := Load(t.TempDir())
	if err != nil || len(warns) != 0 || cfg != (Config{}) {
		t.Errorf("cfg=%+v warns=%v err=%v", cfg, warns, err)
	}
}

func TestLoad_Values(t *testing.T) {
	root := writeConfig(t, "goos: windows\ngoarch: arm64\npkgsite: never\npkgsite_pseudo_version: true\n")
	cfg, warns, err := Load(root)
	if err != nil || len(warns) != 0 {
		t.Fatalf("warns=%v err=%v", warns, err)
	}
	want := Config{GOOS: "windows", GOARCH: "arm64", Pkgsite: "never", PkgsitePseudoVersion: true}
	if cfg != want {
		t.Errorf("cfg = %+v, want %+v", cfg, want)
	}
}

func TestLoad_UnknownKey(t *testing.T) {
	root := writeConfig(t, "goarc: arm64\n")
	cfg, warns, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(warns) != 1 || !strings.Contains(warns[0], `"goarc"`) {
		t.Errorf("warns = %v", warns)
	}
	if cfg.GOARCH != "" {
		t.Errorf("GOARCH = %q", cfg.GOARCH)
	}
}

func TestLoad_InvalidValue(t *testing.T) {
	for _, body := range []string{"goos: plan10\n", "pkgsite: sometimes\n", "pkgsite_pseudo_version: maybe\n"} {
		_, _, err := Load(writeConfig(t, body))
		if err == nil || !strings.Contains(err.Error(), RelPath) {
			t.Errorf("%q: want error naming the file, got %v", body, err)
		}
	}
}

func TestValidatePkgsite(t *testing.T) {
	for _, ok := range []string{"auto", "always", "never", "https://pkgsite.internal.example"} {
		if err := ValidatePkgsite(ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{"sometimes", "pkgsite.example", ""} {
		if err := ValidatePkgsite(bad); err == nil {
			t.Errorf("%q must be rejected", bad)
		}
	}
}
