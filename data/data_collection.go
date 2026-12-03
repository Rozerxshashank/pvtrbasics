package data

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/privateerproj/privateer-sdk/config"
)

// Payload is the folder being checked.
type Payload struct {
	Config *config.Config
	Root   string           // absolute path
	Files  map[string]int64 // top-level name -> size (0 for dirs)
}

// Loader lists the top level of vars.path.
func Loader(cfg *config.Config) (payload any, err error) {
	raw, _ := cfg.Vars["path"].(string)
	if raw == "" {
		return nil, fmt.Errorf("vars.path is empty: set it to the project folder to check")
	}
	root, err := filepath.Abs(raw)
	if err != nil {
		return nil, fmt.Errorf("resolving %q: %w", raw, err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("reading project folder %s: %w", root, err)
	}

	files := make(map[string]int64, len(entries))
	for _, e := range entries {
		var size int64
		if !e.IsDir() {
			if info, err := e.Info(); err == nil {
				size = info.Size()
			}
		}
		files[e.Name()] = size
	}
	return Payload{Config: cfg, Root: root, Files: files}, nil
}
