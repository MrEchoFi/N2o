# Contributing to N2o

Thank you for considering a contribution to N2o. Contributions of code, tests, documentation, bug reports, design feedback, and reproducible examples are welcome.

Our goal is to keep N2o focused, approachable, and useful for real world-blockout workflows.

## Before you start

1. Read the [README](README.md) to understand the current scope and commands.
2. Search existing issues and pull requests so work is not duplicated.
3. For a large change, new subsystem, or breaking CLI change, open an issue or discussion first. Explain the problem and proposed approach before investing in a large implementation.
4. For a small, clearly scoped fix, you can usually open a pull request directly.

## Development setup

Requirements:

- Go 1.23 or newer.
- Git.
- Native compiler and graphics/window-system dependencies required by Raylib-Go on your OS.

Clone the repository and install dependencies:

```bash
git clone https://github.com/<YOUR_GITHUB_USERNAME>/N2o.git
cd N2o
go mod download
```

Build the CLI:

```bash
go build -o nos .
```

## Local quality checks

Before submitting a pull request, run the checks relevant to your change:

```bash
# Format all Go files
gofmt -w $(find . -name '*.go' -not -path './vendor/*')

# Run tests
go test ./...

# Run static analysis
go vet ./...

# Build the CLI
go build -o nos .
```

A Raylib-Go build may require native development libraries even when the changed code is not in the renderer. If a check cannot run on your platform, include the exact command and error in the pull request rather than reporting it as passed.

## Contribution guidelines

### Go code

- Follow standard Go formatting and idioms.
- Keep functions focused and return actionable errors.
- Validate user-provided paths, IDs, dimensions, and CLI values.
- Avoid adding dependencies for functionality that can reasonably use the standard library.
- Keep resource ownership clear. Raylib models, textures, sounds, and other GPU resources must be released when no longer needed.
- Do not silently change the meaning of existing world JSON fields.

### World format and compatibility

- Treat building IDs as stable identifiers. Do not regenerate or mutate an ID unexpectedly during an edit or replacement operation.
- Keep world JSON human-readable and deterministic where practical.
- If a change modifies the world schema, explain the compatibility impact and consider a version migration strategy.
- Validate malformed or unsupported world data and return useful error messages.
- Keep model paths portable. Prefer paths relative to the world JSON file rather than machine-specific absolute paths.

### CLI design

- Keep command names and flags predictable.
- Add help text for every new public flag.
- Provide safe defaults and validate incompatible values.
- Preserve existing command behavior unless a change is intentional and documented.
- Update README examples whenever CLI syntax or defaults change.

### Tests and documentation

- Add or update tests for behavior changes and bug fixes.
- Include a small reproducible example when a bug involves world JSON or model assignment.
- Update relevant documentation, examples, and help text.
- Do not claim a feature is supported until it is implemented and tested.

## Pull request process

1. Create a focused branch for your change.
2. Keep each pull request centered on one problem or closely related set of changes.
3. Describe the user problem, implementation, and any trade-offs.
4. List the commands you ran and their results.
5. Include screenshots or a short recording for visible renderer changes when practical. Do not include copyrighted or unlicensed assets without permission.
6. Mention any breaking changes, world-format changes, or new dependencies clearly.
7. Be responsive to review feedback and keep the discussion respectful.

The maintainers may request changes, defer work, or close a proposal that does not fit the project's current direction. A contribution is not considered accepted until it has been reviewed and merged by a maintainer.

## Reporting vulnerabilities

Do not report security vulnerabilities in a public issue or pull request. Follow the private process in [SECURITY.md](SECURITY.md).

## Community expectations

All contributors are expected to follow the [Code of Conduct](CODE_OF_CONDUCT.md).

Thank you for helping make N2o better.
