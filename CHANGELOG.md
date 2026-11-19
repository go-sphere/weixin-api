# Changelog

## Unreleased

## v0.0.1 (2026-11-19)

### Added

- Typed WeChat server API client suite (`miniprogram`, `official`) generated
  from official documentation on top of the shared `core` runtime
  (`EndpointClient`, `Client`, `Cache`, `MessageCrypto`, `JSSDKConfig`,
  `APISecurity`).
- `ModifiedRequest.StripQueryExceptAccessToken`: additive decorator option set
  by `APISecurity.ModifyRequest` so encrypted requests strip clear-text query
  parameters (`appid`, `secret`, `openid`, `js_code`, etc.) from the URL while
  preserving `access_token` (and runtime `pay_sig`/`signature` when signing is
  active).
- `tools/docsync`: three-stage documentation crawler, deterministic extractor,
  OpenAPI 3.0 emitter, Go client generator, and wire-parity suite.
- `examples/gin-login`: runnable Gin example demonstrating Mini Program
  `GetSnsJscode2Session` and Official Account web OAuth2 login.

### Security

- `core`: removed the `req == nil` short-circuit in
  `EndpointClient.modifyRequest` so covered endpoints with a nil request still
  run `RequestModifier.ModifyRequest` (AES-GCM encryption and RSA-PSS signing).
- `core`: stripped clear-text request parameters from URL queries when
  `APISecurity` encrypts a request.
- `core`: switched `MessageCrypto.VerifyURLSignature`, `VerifyBodySignature`,
  and `VerifySignature` to `crypto/subtle.ConstantTimeCompare`.
- `examples/gin-login`: generated a fresh cryptographic random `state` on every
  `/api/oa/login`, required a matching `wx_oauth_state` cookie on
  `/api/oa/callback`, and rejected protocol-relative (`//`), backslash, and
  CR/LF targets in `safeRedirectTarget`.

### Fixed

- `core`: checked `resp.StatusCode != http.StatusOK` in `fetchAccessToken`;
  bounded reads in `fetchAccessToken` and `EndpointClient.do` to
  `maxResponseSize+1` and returned an error when a response exceeds
  `maxResponseSize`; resolved `c.Credentials()` once in `fetchAccessToken`; and
  cloned `http.DefaultTransport` with `MaxIdleConnsPerHost: 16` in `NewClient`.
- `tools/docsync`: emitted `Parameters` and `RequestBody` on `BinaryResponse`
  operations in `swagger.go`; honoured `Field.ItemsType` for primitive/object
  array schemas; passed `Field.Desc` into `normalizeFieldType` for body fields
  in `llm.go` and decoded `"description"` into `Field.Desc`; pre-populated crawl
  `seen` with canonicalized seeds and `out.page.Canonical`; bound-drained
  non-200 response bodies (`io.CopyN(..., 4096)`); and configured
  `MaxIdleConnsPerHost: max(8, *workers)` on the crawler transport.
- Build and lint hygiene: removed the tracked `tools/docsync/docsync` binary,
  updated `.gitignore` and `.gitattributes`, fixed `errcheck`/`staticcheck`/
  `nilaway` issues across all three modules, and updated `Makefile` `fmt` and
  `lint` targets to check every module in `GO_MOD_DIRS`.
