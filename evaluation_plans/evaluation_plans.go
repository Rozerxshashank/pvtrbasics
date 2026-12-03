package evaluation_plans

import (
	"github.com/gemaraproj/go-gemara"

	"github.com/Rozerxshashank/pvtrbasics/data"
	"github.com/Rozerxshashank/pvtrbasics/evaluation_plans/reusable_steps"
)

// TypedStep is the signature every step in this plugin uses. It receives the
// plugin's own data.Payload rather than an untyped any; the SDK's typed
// registration helpers (pluginkit.AddEvaluationSuiteTyped and
// ...TypedForAllCatalogs) adapt it to gemara.AssessmentStep. Always register
// through those helpers: wrapping a step in a local closure erases its
// function name from the evaluation log.
type TypedStep func(data.Payload) (gemara.Result, string, gemara.ConfidenceLevel)

var (
	// Add more entries here if other catalogs or catalog versions are adopted by the plugin
	// Then use pluginkit.AddEvaluationSuiteTyped to make these available to the user
	// Exported so package main can reference it. snake_case preserves the
	// catalog id's casing, and most ids are lowercase, so the Suite_ prefix
	// is what guarantees the identifier is exported.
	Suite_REPO_Basics = map[string][]TypedStep{
		// For best results, ensure every assessment id is represented in this map
		"REPO.Basics.CN01.AR01": {
			/* The project root MUST contain a non-empty README file.
			 */
			reusable_steps.HasReadme,
		},
		"REPO.Basics.CN02.AR01": {
			/* The project root MUST contain a LICENSE file.
			 */
			reusable_steps.HasLicense,
		},
		"REPO.Basics.CN03.AR01": {
			/* The project MUST contain a SECURITY.md file at its root or in .github/.
			 */
			reusable_steps.HasSecurityPolicy,
		},
		"REPO.Basics.CN04.AR01": {
			/* The project root MUST NOT contain a .env file.
			 */
			reusable_steps.NoDotEnv,
		},
		"REPO.Basics.CN04.AR02": {
			/* The project root MUST contain a .gitignore file.
			 */
			reusable_steps.HasGitignore,
		},
	}
)
