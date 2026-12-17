# Contributing

Contributions are welcome! If you find a bug or have a suggestion, please open an issue or a pull request.
I especially appreciate any help keeping up with endpoint and data model changes.

## Pull Requests

### Fork the project
1. [Fork the project to your own GitHub profile.](https://help.github.com/articles/fork-a-repo/)
2. [Clone the forked repository](https://help.github.com/articles/cloning-a-repository/) onto your local machine.
3. `git remote add upstream https://github.com/JoshGuarino/PokeGo` to create a remote handle to the upstream repo.
4. `git pull upstream main` to ensure you have the latest main code.
5. `git checkout -b branch-name` (replacing branch-name with a suitable name) to create a branch for your changes.

### Push it
1. `git add .` to stage your changed files.
2. `git commit -m 'commit message'` (replacing commit message with a description of the work done) to commit your changes.
3. `git push my-fork-name branch-name` to push your changes to your own GitHub repository.
4. Go to the PokeGo GitHub repo and you should see your recently pushed branches.
5. Follow GitHub's instructions to submit a pull request.

Every pull request runs the full CI pipeline: lint, format check, vulnerability scan, and the test
suite against the live PokeAPI staging environment across three Go versions.

Pull requests are merged with a regular merge, not a squash — the commit history is what the
release changelog is built from, so keep commits meaningful (see commit conventions below).

## Local Development

The Makefile is the interface for everything:

| Target | What it does |
| - | - |
| `make test` | Runs the test suite. These are live integration tests against PokeAPI staging, so green means "contacted the API and passed" |
| `make test-verbose` | Same, with per-test output |
| `make test-cover` / `test-cover-verbose` | Same, with a `cover.out` coverage profile |
| `make lint` | `go vet ./...` |
| `make fmt-check` | Fails if any Go source is not gofmt'd |
| `make vulncheck` | Scans the module and standard library for known vulnerabilities |
| `make validate` | Validates the data models against the live PokeAPI production API (see below) |
| `make tidy` | `go mod tidy` |

Tests run against **staging** (`staging.pokeapi.co`) automatically, while `make validate` checks
against **production** — so you can verify your model changes against the real API your users
consume before opening a pull request.

## Commit Conventions

Commits follow conventional commits, because the release changelog is generated directly from
commit titles — your commit title is a line in the release notes:

- `feat: add something new` — new functionality
- `fix: correct something broken` — bug fixes
- `ci:`, `refactor:`, `docs:`, `chore:` — supporting work
- A scope is optional but encouraged: `feat(client): add currency resources`

Breaking changes append `!` to the type and note the change in the body:

```
fix(models)!: replace Item.Cost with per-currency Prices

(BREAKING)
```

Breaking commits are rendered into a dedicated "Breaking Changes" section of the release notes,
which is why the marker matters.

## Adding an Endpoint or Resource

When PokeAPI adds an endpoint (it happens — three arrived in one update), the checklist is:

1. Add the endpoint key to the `Root` struct in `pkg/models/root.go`
2. Add the model structs — one file per resource group in `pkg/models/`
3. Add the resource group in `pkg/resources/<group>/`, mirroring any existing group, and wire it
   into `pkg/client.go`
4. Add a row to the `samples` map in `cmd/validate/main.go` — the validator's coverage check will
   flag any modeled endpoint without a sample
5. Add tests, mirroring the existing resource group tests
6. Add a docs page (or section) and a row to the README table

Then run `make validate` locally to confirm your models match the live API.

## Scheduled Workflows

Two workflows run on a weekly schedule, independent of code changes:

- **Validate** — runs the contract validator against production. If the API has drifted from the
  models, the run fails and a "Schema drift detected" issue is opened automatically (deduplicated,
  so repeated failures extend the same issue rather than opening new ones).
- **Smoke** — runs the full test suite against staging, catching behavioral changes that
  structural validation cannot see.

If one of these goes red without any recent code changes, the API moved — the drift report
attached to the failed run names the exact PokeAPI deployment that caused it.

## Release Process (Maintainer)

1. Merge the pull request with a regular merge.
2. Optionally dry-run the release pipeline with the `Release` workflow's `workflow_dispatch` trigger
   (runs goreleaser in snapshot mode, publishes nothing).
3. Push a tag: `git tag v1.x.y && git push origin v1.x.y`. Goreleaser cuts the GitHub release with
   the changelog grouped by type, with breaking changes at the top.

## Issues

If you find a bug or have a suggestion, please open an issue.   
Please include as much information as possible, such as steps to reproduce the issue and any error messages.    
It would also be helpful if you could provide a code snippet or example that demonstrates the issue.
Also let me know if you have any problems with creating a pull request.
