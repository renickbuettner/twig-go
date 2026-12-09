# Security Policy

## Supported versions

The latest `0.x` release and `main`. Older releases do not get fixes; please upgrade.

## Report privately

Do not open public issues for vulnerabilities. Use
[GitHub Security Advisories](https://github.com/renickbuettner/twig-go/security/advisories/new)
or write to [complains@renick.io](mailto:complains@renick.io) with the affected version, impact and
a minimal reproduction. Please keep details private until a fix is released.

## Scope and threat model

- Templates are **trusted by default**. Do not render attacker-controlled templates in an engine
  that exposes callbacks or the filesystem. The Go API does not expose twig-rs' sandbox or resource
  limits yet, so untrusted templates are not supported through this package.
- Custom filters, functions and tests are Go code running with your privileges.
- `TemplatesDir` gives templates read access to that directory tree; keep it free of secrets.
- The engine itself is Rust; issues in the template language itself belong in
  [twig-rs](https://github.com/renickbuettner/twig-rs/security).
- `twig-fetch` verifies the SHA-256 of a download against `checksums.txt` from the same release; this
  protects against corruption, not against a compromised release.
