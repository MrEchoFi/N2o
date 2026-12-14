# Security Policy

The N2o maintainers take security reports seriously. Please report vulnerabilities privately so users are not exposed before a fix is available.

## Supported versions

Until the project publishes a formal release-support table, security fixes are considered for:

- The latest maintained default branch.
- The latest published stable release, if one exists.

Older commits, forks, and unmaintained builds may not receive security fixes.

## How to report a vulnerability

**Do not open a public GitHub issue, discussion, or pull request for an undisclosed vulnerability.**

Preferred method:

1. Open the N2o repository on GitHub.
2. Go to **Security**.
3. Use **Report a vulnerability** / GitHub Security Advisories if private vulnerability reporting is enabled.
4. Include the affected version or commit, impact, reproduction steps, and a suggested mitigation if known.

If private vulnerability reporting is not enabled, contact the repository owner privately using the verified contact method shown on the maintainer's GitHub profile. Do not send exploit details to an unverified address copied from an issue or third-party page.

## What to include

- A concise description of the vulnerability.
- Affected versions, commits, commands, or subsystems.
- Steps to reproduce in a safe test environment.
- The potential impact and any known preconditions.
- Logs or proof-of-concept material, with secrets and personal data removed.

Please do not include real user data, credentials, private keys, or destructive payloads in a report.

## Response and disclosure

The maintainers will review reports, may ask for clarification, and will coordinate a fix and disclosure with the reporter where feasible. Do not publicly disclose the issue until the maintainers and reporter have agreed that users have had a reasonable opportunity to update.

N2o does not promise a fixed response or resolution time. Reports will be handled as promptly as project capacity allows.

## Scope

Reports may concern N2o's CLI, world-file handling, model-path handling, dependency usage, build/release workflow, or other code maintained in this repository. Issues in Raylib-Go, Cobra, Go, operating systems, or unrelated third-party components should be reported to their respective maintainers as well; please explain any N2o-specific impact.
