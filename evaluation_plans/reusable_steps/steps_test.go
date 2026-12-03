package reusable_steps

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gemaraproj/go-gemara"

	"github.com/Rozerxshashank/pvtrbasics/data"
)

// payloadFor writes files to a temp dir and returns their Payload.
func payloadFor(t *testing.T, files map[string]string) data.Payload {
	t.Helper()
	root := t.TempDir()
	sizes := make(map[string]int64, len(files))
	for name, body := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if filepath.Dir(name) == "." {
			sizes[name] = int64(len(body))
		}
	}
	return data.Payload{Root: root, Files: sizes}
}

func TestSteps(t *testing.T) {
	tests := []struct {
		name  string
		step  func(data.Payload) (gemara.Result, string, gemara.ConfidenceLevel)
		files map[string]string
		want  gemara.Result
	}{
		{"readme present", HasReadme, map[string]string{"README.md": "# hi"}, gemara.Passed},
		{"readme any extension or case", HasReadme, map[string]string{"readme.rst": "hi"}, gemara.Passed},
		{"readme empty", HasReadme, map[string]string{"README.md": ""}, gemara.Failed},
		{"readme missing", HasReadme, map[string]string{}, gemara.Failed},

		{"license present", HasLicense, map[string]string{"LICENSE": "MIT"}, gemara.Passed},
		{"copying counts as license", HasLicense, map[string]string{"COPYING": "GPL"}, gemara.Passed},
		{"license missing", HasLicense, map[string]string{}, gemara.Failed},

		{"security policy at root", HasSecurityPolicy, map[string]string{"SECURITY.md": "x"}, gemara.Passed},
		{"security policy in .github", HasSecurityPolicy, map[string]string{".github/SECURITY.md": "x"}, gemara.Passed},
		{"security policy missing needs review", HasSecurityPolicy, map[string]string{}, gemara.NeedsReview},

		{"no .env", NoDotEnv, map[string]string{"main.go": "package main"}, gemara.Passed},
		{".env present", NoDotEnv, map[string]string{".env": "KEY=1"}, gemara.Failed},

		{"gitignore present", HasGitignore, map[string]string{".gitignore": "bin/"}, gemara.Passed},
		{"gitignore missing", HasGitignore, map[string]string{}, gemara.Failed},

		{"placeholder not run", NotImplemented, map[string]string{}, gemara.NotRun},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, msg, _ := tc.step(payloadFor(t, tc.files))
			if got != tc.want {
				t.Errorf("result = %v (%q), want %v", got, msg, tc.want)
			}
		})
	}
}
