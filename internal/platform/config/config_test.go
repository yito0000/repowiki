package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/platform/workspace"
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
		if err == nil || !strings.Contains(err.Error(), string(workspace.Config)) {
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

func TestLoad_LLMSettings(t *testing.T) {
	root := writeConfig(t, "language: ja\ninstructions: 常体で書く\nmodels: {summary: claude-haiku-5-5}\nfile_page_lines: 300\n")
	cfg, warns, err := Load(root)
	if err != nil || len(warns) != 0 {
		t.Fatalf("warns=%v err=%v", warns, err)
	}
	cfg = cfg.WithDefaults()
	if cfg.Language != "ja" || cfg.Instructions != "常体で書く" || cfg.Models.Summary != "claude-haiku-5-5" || cfg.Models.Page != DefaultPageModel || cfg.FilePageLines != 300 || cfg.FilePageDecls != DefaultFilePageDecls {
		t.Errorf("cfg = %+v", cfg)
	}
	if _, _, err := Load(writeConfig(t, "file_page_lines: 0\n")); err == nil {
		t.Error("want error for a non-positive threshold")
	}
}

func TestLoad_SequenceMaxDepth(t *testing.T) {
	cfg, _, err := Load(writeConfig(t, "sequence_max_depth: 8\n"))
	if err != nil || cfg.WithDefaults().SequenceMaxDepth != 8 {
		t.Errorf("cfg = %+v, err = %v", cfg, err)
	}
	if got := (Config{}).WithDefaults().SequenceMaxDepth; got != 5 {
		t.Errorf("default = %d", got)
	}
	if _, _, err := Load(writeConfig(t, "sequence_max_depth: 0\n")); err == nil {
		t.Error("want error for a non-positive depth")
	}
}

func TestDefaults_Language(t *testing.T) {
	t.Setenv("LANG", "ja_JP.UTF-8") // ロケールから決めない
	if got := (Config{}).WithDefaults().Language; got != "en" {
		t.Errorf("default language = %q", got)
	}
}

func TestWriteInitial(t *testing.T) {
	root := t.TempDir()
	wrote, err := WriteInitial(root)
	if err != nil || !wrote {
		t.Fatalf("wrote=%v err=%v", wrote, err)
	}
	data, _ := os.ReadFile(filepath.Join(root, ".repowiki", "config.yaml"))
	if !strings.Contains(string(data), "\nlanguage: en\n") {
		t.Errorf("config = %q", data)
	}
	cfg, _, err := Load(root)
	if err != nil || cfg.Language != "en" {
		t.Errorf("cfg = %+v, err = %v", cfg, err)
	}
	if wrote, _ := WriteInitial(root); wrote {
		t.Error("must not overwrite an existing config")
	}
}

func TestLoad_InferForeignKeys(t *testing.T) {
	cfg, _, err := Load(writeConfig(t, "infer_foreign_keys: true\n"))
	if err != nil || !cfg.InferForeignKeys {
		t.Errorf("cfg = %+v, err = %v", cfg, err)
	}
	if cfg, _, _ := Load(t.TempDir()); cfg.WithDefaults().InferForeignKeys {
		t.Error("the default must be false")
	}
	if _, _, err := Load(writeConfig(t, "infer_foreign_keys: maybe\n")); err == nil || !strings.Contains(err.Error(), "infer_foreign_keys") {
		t.Errorf("err = %v", err)
	}
}

func TestLoad_GenerateSettings(t *testing.T) {
	cfg, warns, err := Load(writeConfig(t, "callgraph: cha\nconcurrency: 8\nusage_limit: 30\n"))
	if err != nil || len(warns) != 0 {
		t.Fatalf("warns=%v err=%v", warns, err)
	}
	if cfg.CallGraph != "cha" || cfg.Concurrency != 8 || cfg.UsageLimit != 30 {
		t.Errorf("cfg = %+v", cfg)
	}
	for body, want := range map[string][]string{
		"callgraph: rta\n":    {string(workspace.Config), "callgraph", "vta, cha"},
		"concurrency: 0\n":    {"concurrency", "1 or more"},
		"usage_limit: 150\n":  {"usage_limit", "between 1 and 100"},
		"usage_limit: many\n": {"usage_limit", "integer"},
	} {
		_, _, err := Load(writeConfig(t, body))
		if err == nil {
			t.Errorf("%q: no error", body)
			continue
		}
		for _, w := range want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%q: error %q does not contain %q", body, err, w)
			}
		}
	}
}

func TestLoad_NotAllowedInFile(t *testing.T) {
	// 実行する人が決める設定は、書かれていても読まない
	cfg, warns, err := Load(writeConfig(t, "allow_credits: true\nuser_settings: true\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg != (Config{}) {
		t.Errorf("cfg = %+v", cfg)
	}
	if len(warns) != 2 || !strings.Contains(warns[0], "--allow-credits") || !strings.Contains(warns[1], `unknown key "user_settings"`) {
		t.Errorf("warns = %v", warns)
	}
}
