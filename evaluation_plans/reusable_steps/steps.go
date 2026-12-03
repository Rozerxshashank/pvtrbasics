package reusable_steps

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gemaraproj/go-gemara"

	"github.com/Rozerxshashank/pvtrbasics/data"
)

// NotImplemented is a placeholder for unwritten steps.
func NotImplemented(payload data.Payload) (result gemara.Result, message string, confidence gemara.ConfidenceLevel) {
	return gemara.NotRun, "Not implemented", confidence
}

// findTopLevel matches names ignoring case and extension.
func findTopLevel(payload data.Payload, names ...string) (string, bool) {
	for entry := range payload.Files {
		base := strings.TrimSuffix(entry, filepath.Ext(entry))
		for _, name := range names {
			if strings.EqualFold(base, name) || strings.EqualFold(entry, name) {
				return entry, true
			}
		}
	}
	return "", false
}

// HasReadme checks for a non-empty README.
func HasReadme(payload data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	name, ok := findTopLevel(payload, "README")
	if !ok {
		return gemara.Failed, "no README file at the project root", gemara.High
	}
	if payload.Files[name] == 0 {
		return gemara.Failed, fmt.Sprintf("%s is empty", name), gemara.High
	}
	return gemara.Passed, fmt.Sprintf("found %s", name), gemara.High
}

// HasLicense checks for a LICENSE, LICENCE or COPYING file.
func HasLicense(payload data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	if name, ok := findTopLevel(payload, "LICENSE", "LICENCE", "COPYING"); ok {
		return gemara.Passed, fmt.Sprintf("found %s", name), gemara.High
	}
	return gemara.Failed, "no LICENSE file at the project root", gemara.High
}

// HasSecurityPolicy checks for SECURITY.md at the root or in .github/.
// Missing is NeedsReview: it may be inherited from the owner's .github repo.
func HasSecurityPolicy(payload data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	if name, ok := findTopLevel(payload, "SECURITY"); ok {
		return gemara.Passed, fmt.Sprintf("found %s", name), gemara.High
	}
	if _, err := os.Stat(filepath.Join(payload.Root, ".github", "SECURITY.md")); err == nil {
		return gemara.Passed, "found .github/SECURITY.md", gemara.High
	}
	return gemara.NeedsReview, "no SECURITY.md here; it may come from the owner's .github repo, check manually", gemara.Medium
}

// NoDotEnv fails if a .env file is at the root.
func NoDotEnv(payload data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	if _, ok := payload.Files[".env"]; ok {
		return gemara.Failed, ".env file at the project root", gemara.High
	}
	return gemara.Passed, "no .env at the project root", gemara.High
}

// HasGitignore checks for a .gitignore.
func HasGitignore(payload data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	if _, ok := payload.Files[".gitignore"]; ok {
		return gemara.Passed, "found .gitignore", gemara.High
	}
	return gemara.Failed, "no .gitignore at the project root", gemara.High
}
