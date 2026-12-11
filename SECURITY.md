# Security Policy

## Supported Versions

Security fixes are backported to the latest minor release of `github.com/code-visionary/d.universe-go`.

## Reporting a Vulnerability

Please **do not** report security vulnerabilities through public GitHub issues.

Instead, report them privately via GitHub Security Advisories for `code-visionary/d.universe-go` or email `security@vaidapp.com.br` with:

- A description of the vulnerability and potential impact.
- Reproduction steps or a minimal proof of concept.
- Affected package(s) (`core`, `webhooks`, `api`) and Go version.

## Security Design Guarantees

- **Zero third-party runtime dependencies** in the root Go module (`go.mod`) to minimize supply-chain exposure.
- **Constant-time signature verification** (`crypto/subtle`) for Standard Webhooks HMAC-SHA256 verification with strict `whsec_` prefix validation and ±5-minute replay tolerance.
- **Credential redaction:** `client_secret` and OAuth Bearer access tokens are never logged or included in string representations or error messages.
