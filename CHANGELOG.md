# Changelog

## Unreleased

Alignment with the Nansen API documentation and OpenAPI schema as checked on
2026-12-31.

### Compatibility

- Endpoint-specific chain validation, November 2026 retirements and the
  announced February 2027 retirement schedule. Existing chain constants remain
  available for source compatibility; invalid mixed lists fail rather than
  silently discarding chains.
- Reject Fund on current Smart Money Holdings (regular and exact requests),
  retain the historical Fund cohort, and mark dated live Smart Trader labels
  deprecated.
- Support Token Screener native-token filtering and migrate the deprecated
  boolean trader filter; reject incompatible date/timeframe combinations.
- Omit the zero-value Who Bought/Sold date range to use the provider's default.
- Decode structured API errors while retaining legacy details and status-based
  sentinels. Do not retry explicit API-key credit-cap exhaustion.
- Per-request response metadata for credit usage, request IDs, deprecation/
  sunset warnings and rate limits. Honor retry hints for transient errors.
- Typed optional profiler label hint; preserve existing raw/unknown fields.

### Added

- 33 read-only API routes covering account, Fund Holdings, Smart Money perp
  trades and leaderboard, Hyperliquid analytics, token OHLCV (single/batch),
  transfers, holders and flows, address transactions and Solana transaction
  lookup, project financials, and remaining documented historical routes.
- Exact decimal values in new analytics response models and filters;
  nullable/missing responses are not converted to zero.
- Stable v1 historical routes and explicitly retained beta routes; no
  deprecated beta aliases for migrated methods.
- OpenAPI-based generation script and mock route/serialization and regression
  tests. No additional Go runtime dependencies.

No automatic changes to caller code or historical stored data are made.
