# Security Policy

## Supported Versions

We currently provide security fixes for the latest goblst release line.

| Release Line | Supported          |
| ------------ | ------------------ |
| 1.x          | :white_check_mark: |
| < 1.0        | :x:                |

## Reporting a Vulnerability

Please do not report security vulnerabilities in public GitHub issues, discussions, or pull requests.

Private vulnerability reporting is enabled on GitHub for this repository and is the preferred reporting channel:

1. Go to the repository [Security](https://github.com/trilitech/goblst/security) page.
2. Open the advisories section.
3. Use **Report a vulnerability** to send the report privately.

If GitHub private reporting is not suitable for your case, email [security@tezos.com](mailto:security@tezos.com).

When possible, include:

- A clear description of the issue and the impacted component (BLS12-381 signatures, cgo bindings, or the bundled BLST code).
- Steps to reproduce the problem or a proof of concept.
- The affected goblst version, your Go version and platform, and any relevant configuration.
- Any suggested mitigations or fixes you are aware of.

Never include private keys, credentials, or other secrets in a report: redact them from code samples and logs.

We will review the report, acknowledge receipt, and coordinate remediation privately.
