---
paths:
  - "webui/*.go"
  - "libjw/**"
  - "helpers/**"
  - "main.go"
  - "Dockerfile"
  - "compose.yaml"
---
# Backend and security

## HTTP API
- Register routes in `handler()` with the method in the pattern. The wrapper there applies the security headers and the Host, Origin, `Sec-Fetch-Site` and `X-JW-Study` checks; never serve a route outside it.
- Writes use POST. GET never changes user data.
- Validate every path value, query value and database key against an anchored regular expression or a fixed list before use.
- A database key that the browser may read or write must match `allowedKey`. Keep internal keys out of it.
- Answer with `respond()`. Send upstream failures to `unavailable()`, which logs the cause and shows the user a generic message in Portuguese.
- Keep serving cached content when the provider is offline.

## Content and downloads
- Fetch external content only through `jwhttp.Download` or `DownloadContext`, always with a byte limit. They enforce HTTPS and the provider's domains.
- Provider HTML reaches the browser only through `safeContent`, which rebuilds it from an allowlist. Extend the allowlist; never pass source markup through.
- Open files whose name comes from a request or an archive through `os.Root` or `os.OpenInRoot`.
- Download to a temporary file, verify it, then rename it into place.
- Detect image types from the content, never from the provider's header or the file name.

## Runtime
- The server listens on 127.0.0.1. Only the container listens on all interfaces, and Compose publishes the port on 127.0.0.1.
- Keep the container non-root, read-only, without capabilities and with `no-new-privileges`.

## Tests
- Use the standard `testing` package with table-driven cases; no assertion library.
- Build and test with `-tags sqlite_omit_load_extension`.
- A change to a boundary check adds a case to `webui/security_test.go`.
