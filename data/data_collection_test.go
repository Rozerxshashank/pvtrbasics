package data

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/privateerproj/privateer-sdk/config"
)

func TestLoader(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, ".github"), 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := Loader(&config.Config{Vars: map[string]any{"path": root}})
	if err != nil {
		t.Fatal(err)
	}
	p := got.(Payload)
	if p.Root != root {
		t.Errorf("Root = %q, want %q", p.Root, root)
	}
	if p.Files["README.md"] != 4 {
		t.Errorf("README.md size = %d, want 4", p.Files["README.md"])
	}
	if size, ok := p.Files[".github"]; !ok || size != 0 {
		t.Errorf(".github = %d, %v; want 0, true", size, ok)
	}
}

func TestLoaderErrors(t *testing.T) {
	for name, vars := range map[string]map[string]any{
		"no path":      {},
		"missing path": {"path": filepath.Join(t.TempDir(), "nope")},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Loader(&config.Config{Vars: vars}); err == nil {
				t.Error("want an error")
			}
		})
	}
}
