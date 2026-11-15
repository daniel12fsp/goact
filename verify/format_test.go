package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

type formatTestFS struct {
	fs.FS
	blocked string
	reads   []string
}

func (f *formatTestFS) ReadDir(name string) ([]fs.DirEntry, error) {
	f.reads = append(f.reads, name)
	if name == f.blocked {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrPermission}
	}
	return fs.ReadDir(f.FS, name)
}

func TestDiscoverFormatFiles(t *testing.T) {
	source := &formatTestFS{
		FS: fstest.MapFS{
			".devcontainer/.local/private/generated.go": {},
			".git/objects/bad.go":                       {},
			"pkg/.cache/generated.go":                   {},
			"pkg/.hidden.go":                            {},
			"pkg/tagged_linux.go":                       {Data: []byte("//go:build never_enabled\n\npackage pkg\n")},
			"pkg/source_test.go":                        {},
			"testdata/fixture.go":                       {},
			"vendor/source.go":                          {},
			"nested/module/source.go":                   {},
			"-source.go":                                {},
			"source with spaces.go":                     {},
			"README.md":                                 {},
		},
		blocked: ".devcontainer",
	}
	files, err := discoverFormatFiles(source)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"./-source.go", "./nested/module/source.go", "./pkg/.hidden.go",
		"./pkg/source_test.go", "./pkg/tagged_linux.go", "./source with spaces.go",
		"./testdata/fixture.go", "./vendor/source.go",
	}
	for i := range want {
		want[i] = filepath.FromSlash(want[i])
	}
	if !reflect.DeepEqual(files, want) {
		t.Fatalf("files = %q, want %q", files, want)
	}
	for _, name := range source.reads {
		if name != "." && strings.Contains(name, ".") {
			t.Errorf("read hidden directory %q", name)
		}
	}
}

func TestDiscoverFormatFilesErrors(t *testing.T) {
	for _, blocked := range []string{".", "pkg"} {
		t.Run(blocked, func(t *testing.T) {
			source := &formatTestFS{FS: fstest.MapFS{"pkg/source.go": {}}, blocked: blocked}
			files, err := discoverFormatFiles(source)
			if !errors.Is(err, fs.ErrPermission) || !strings.Contains(err.Error(), "walk "+"\""+blocked+"\"") {
				t.Fatalf("expected contextual permission error for %q, got %v", blocked, err)
			}
			if files != nil {
				t.Fatalf("returned partial files on error: %q", files)
			}
		})
	}
}

func TestBuildPhasesFormatDiscovery(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"tagged_linux.go", "-source.go", "source with spaces.go"} {
		data := "//go:build never_enabled\n\npackage sample\nfunc  f( ) { }\n"
		if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(root, ".generated"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".generated", "bad.go"), []byte("not Go syntax"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config{rootDir: root, enforceGofmt: true, taskTimeout: 10 * time.Second}
	phases, err := buildPhases(cfg, []string{"gofmt"})
	if err != nil {
		t.Fatal(err)
	}
	tk := phases[0].Tasks[0]
	want := []string{"gofmt", "-s", "-l", "./-source.go", "./source with spaces.go", "./tagged_linux.go"}
	if !reflect.DeepEqual(tk.Command, want) {
		t.Fatalf("command = %q, want %q", tk.Command, want)
	}
	r := newRunner(cfg, t.TempDir())
	res := r.runTask(context.Background(), tk)
	if res.ExitCode != 0 || res.FatalErr == nil || len(res.Parsed.Findings) != 3 {
		t.Fatalf("expected formatting findings for all source files: %+v", res)
	}
}

func TestBuildPhasesFormatDiscoveryMissingRoot(t *testing.T) {
	cfg := config{rootDir: filepath.Join(t.TempDir(), "missing")}
	_, err := buildPhases(cfg, []string{"gofmt"})
	if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "gofmt source discovery") {
		t.Fatalf("expected contextual discovery error, got %v", err)
	}
	if _, err := buildPhases(cfg, []string{"boundary"}); err != nil {
		t.Fatalf("disabled formatter must not discover files: %v", err)
	}
}

func TestBuildPhasesFormatEmpty(t *testing.T) {
	cfg := config{rootDir: t.TempDir(), taskTimeout: 10 * time.Second}
	phases, err := buildPhases(cfg, []string{"gofmt"})
	if err != nil {
		t.Fatal(err)
	}
	r := newRunner(cfg, t.TempDir())
	res := r.runTask(context.Background(), phases[0].Tasks[0])
	if res.FatalErr != nil || len(res.Stdout) != 0 {
		t.Fatalf("empty source tree should succeed without traversing directories: %+v", res)
	}
	tk := phases[0].Tasks[0]
	// Commands remain replaceable by callers/tests; execution does not rediscover files.
	tk.Command = []string{"go", "version"}
	tk.Parser = nil
	res = r.runTask(context.Background(), tk)
	if res.FatalErr != nil {
		t.Fatalf("replacement command failed: %v", res.FatalErr)
	}
}
