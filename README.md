# pvtrbasics

A [Privateer](https://github.com/privateerproj/pvtr) plugin that checks a
project folder for a few basic files. It only looks at the local disk, so you
don't need a GitHub token or any cloud account to run it.

I wrote it while learning how Privateer plugins work, so the code is kept
small on purpose.

## Checks

The catalog is `REPO.Basics`, in [data/catalogs](data/catalogs).

| Requirement | What it looks for | Applicability |
| --- | --- | --- |
| `REPO.Basics.CN01.AR01` | a README at the root that isn't empty | basic, recommended |
| `REPO.Basics.CN02.AR01` | a LICENSE, LICENCE or COPYING file at the root | basic, recommended |
| `REPO.Basics.CN03.AR01` | SECURITY.md at the root or in `.github/` | recommended |
| `REPO.Basics.CN04.AR01` | no `.env` file at the root | basic, recommended |
| `REPO.Basics.CN04.AR02` | a `.gitignore` at the root | recommended |

If there's no SECURITY.md the result is Needs Review. GitHub can pick up a
security policy from the owner's `.github` repo, and a check on a local folder
has no way of seeing that. I found this out when the plugin flagged pvtr
itself, which gets its policy from `privateerproj/.github`.

## Running it

You need [pvtr](https://github.com/privateerproj/pvtr#quick-start) and Go.

```sh
go build -o pvtrbasics .
pvtr install --local ./pvtrbasics
```

Then add a `config.yml`:

```yaml
services:
  my-project:
    plugin: local/pvtrbasics
    policy:
      catalogs: ["REPO.Basics"]
      applicability: [recommended]   # [basic] skips the SECURITY.md and .gitignore checks
    vars:
      path: .                        # folder to check
```

and run:

```sh
pvtr run -c config.yml -l info
```

`-l info` is worth adding. pvtr's default log level is `error`, so if every
check passes you see no output at all. The full results go to
`evaluation_results/<service>/<service>.yaml` either way.

## Code layout

The plugin started from `pvtr generate-plugin`. The parts I wrote:

- [data/data_collection.go](data/data_collection.go) has the loader. It reads
  the `path` var and lists the top level of that folder once, before any
  check runs.
- [evaluation_plans/reusable_steps/steps.go](evaluation_plans/reusable_steps/steps.go)
  has one function per check. Each gets the folder listing and returns a
  result, a message and a confidence level.
- [evaluation_plans/evaluation_plans.go](evaluation_plans/evaluation_plans.go)
  maps each requirement ID to its check.

Because the checks only read the listing, the tests in `steps_test.go` just
write a few files to a temp dir. Run them with `go test ./...`.

## License

Apache-2.0
