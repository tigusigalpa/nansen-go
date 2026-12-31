# Nansen AI Golang Client/SDK/Library

![Nansen AI Golang SDK](https://i.postimg.cc/zBnWVQfX/nansen-golang-sdk-hero.jpg)

[![CI](https://github.com/tigusigalpa/nansen-go/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/tigusigalpa/nansen-go/actions/workflows/ci.yml)
[![Tests](https://github.com/tigusigalpa/nansen-go/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/tigusigalpa/nansen-go/actions/workflows/test.yml)
[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat-square&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-green?style=flat-square)](LICENSE)
[![CodeQL](https://github.com/tigusigalpa/nansen-go/actions/workflows/codeql.yml/badge.svg?branch=main)](https://github.com/tigusigalpa/nansen-go/actions/workflows/codeql.yml)
[![Codecov](https://codecov.io/gh/tigusigalpa/nansen-go/graph/badge.svg)](https://codecov.io/gh/tigusigalpa/nansen-go)
[![GitHub Release](https://img.shields.io/github/v/release/tigusigalpa/nansen-go?style=flat-square)](https://github.com/tigusigalpa/nansen-go/releases)
[![GoDoc](https://img.shields.io/badge/godoc-reference-blue?style=flat-square&logo=go)](https://pkg.go.dev/github.com/tigusigalpa/nansen-go)

A Go client for the [Nansen AI API](https://docs.nansen.ai/) that tries to stay out of your way. No third-party
dependencies, no surprises — just the standard library and an API that feels like the rest of your Go code.

**Package:** [pkg.go.dev/github.com/tigusigalpa/nansen-go](https://pkg.go.dev/github.com/tigusigalpa/nansen-go)

**Documentation:** [Docs7 documentation source](docs7) (guides and complete SDK method reference).

> 📖 **[Full documentation available on Wiki](https://github.com/tigusigalpa/nansen-go/wiki)**

## Why you might like it

- **Nothing to vendor.** The whole thing is built on the standard library. `go get` it and you're done — no dependency
  tree to audit.
- **Contexts everywhere.** Every call takes a `context.Context` first, so timeouts and cancellation work exactly the way
  you'd expect.
- **Configured with options, not structs.** `WithBaseURL`, `WithHTTPClient`, `WithTimeout`, `WithRetry` — mix and match
  what you need.
- **Safe to share.** Create one client and hand it to as many goroutines as you like. No locks, no fuss.
- **Typed on purpose.** Chains, sort fields, trader types, and labels are real constants. Optional request fields are
  pointers, so a stray `false` or `0` never sneaks into your JSON.
- **Errors you can actually inspect.** HTTP failures come back as an `*APIError` with the status code, structured Nansen error code, request ID, raw body, and
  response headers — and they play nicely with `errors.Is`.
- **Retries when you want them.** Opt in with `WithRetry` and the client backs off exponentially on 429s, honoring
  `Retry-After`, `RateLimit-Reset`, and `X-RateLimit-Reset` along the way.

## Installation

```bash
go get github.com/tigusigalpa/nansen-go
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/tigusigalpa/nansen-go"
)

func main() {
    client, err := nansen.New(os.Getenv("NANSEN_API_KEY"),
        nansen.WithTimeout(30*time.Second),
        nansen.WithRetry(3, 500*time.Millisecond, 5*time.Second),
    )
    if err != nil {
        log.Fatal(err)
    }

    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

    tf := nansen.Timeframe24H
    resp, err := client.TokenGodMode.TokenScreener(ctx, &nansen.TokenScreenerRequest{
        Chains: []nansen.Chain{nansen.ChainEthereum, nansen.ChainSolana},
        Timeframe: &tf,
        Pagination: &nansen.PaginationRequest{
            Page:    nansen.IntPtr(1),
            PerPage: nansen.IntPtr(20),
        },
    })
    if err != nil {
        log.Fatal(err)
    }

    for _, t := range resp.Data {
        fmt.Printf("%s on %s\n", t.TokenSymbol, t.Chain)
    }
}
```

You'll need a `NANSEN_API_KEY` — grab one from [Nansen](https://nansen.ai/).

## Configuring the client

Everything is optional. Pass only the options you care about; the rest fall back to sensible defaults.

```go
client, err := nansen.New(apiKey,
    nansen.WithBaseURL("https://api.nansen.ai"),
    nansen.WithHTTPClient(&http.Client{Timeout: 10*time.Second}),
    nansen.WithTimeout(30*time.Second),
    nansen.WithRetry(3, 500*time.Millisecond, 5*time.Second),
)
```

| Option           | Description                                                                                            |
|------------------|--------------------------------------------------------------------------------------------------------|
| `WithBaseURL`    | Override the default base URL (`https://api.nansen.ai`).                                               |
| `WithHTTPClient` | Provide a custom `*http.Client`.                                                                       |
| `WithTimeout`    | A default request timeout, used when your context doesn't already carry a deadline.                    |
| `WithRetry`      | Turns on automatic retries with exponential backoff. Takes max attempts, initial delay, and max delay. |

## What's available

The API surface is split into services that hang off the client:

- `client.SmartMoney` — netflows, current and historical holdings, DEX trades, perpetual trades and [PnL leaderboard](docs/smart-money-pnl-leaderboard.md).
- `client.TokenGodMode` — token screener, flow intelligence, flows, who-bought-sold, OHLCV, holders, transfers and Hyperliquid analytics.
- `client.Profiler` — current balances, labels (including premium labels), DEX trades, transactions, transaction lookup and Hyperliquid wallet analytics.
- `client.Portfolio` — DeFi holdings.
- `client.Historical` — point-in-time backtesting data (ten stable v1 routes and three still-beta routes).
- `client.Account` — account plan and remaining API credits.
- `client.Funds` — current Fund holdings, separate from Smart Money.
- `client.Perps` — Hyperliquid perpetual screener and address leaderboard.
- `client.ProjectFinancials` — beta project timeseries, project list, ranking and summary.

The client is read-only. It does not expose order placement, signing or bridge execution.

### Account credits and response headers

Track credits and lifecycle warnings per HTTP attempt, without shared client-global state:

```go
ctx := nansen.WithResponseObserver(context.Background(), func(meta nansen.ResponseMetadata) {
    fmt.Printf("%s: %d credits remaining=%s request=%s sunset=%s\n",
        meta.Path, meta.StatusCode, meta.CreditsRemaining.Lexeme, meta.RequestID, meta.Sunset)
})
account, err := client.Account.Get(ctx)
if err != nil {
    log.Fatal(err)
}
fmt.Println(account.Plan, account.CreditsRemaining.Lexeme)
```

The account response body and header are separate observations. Prefer the
`X-Nansen-Credits-Remaining` metadata value when full microcredit precision is required.
A missing credit header is not a zero balance. Observers are called synchronously
for each received response, including retries; callbacks shared across requests must be concurrency-safe.

### Fund Holdings

Fund wallets are no longer part of the current Smart Money holdings cohort.
Use the separate beta route; it has its own all-chain denominator and does not
provide historical snapshots.

```go
funds, err := client.Funds.Holdings(ctx, &nansen.FundsHoldingsRequest{
    Chains: []nansen.Chain{nansen.ChainEthereum, nansen.ChainSolana},
    Filters: &nansen.FundsHoldingsFilters{IncludeNativeTokens: nansen.BoolPtr(true)},
    Pagination: &nansen.PaginationRequest{Page: nansen.IntPtr(1), PerPage: nansen.IntPtr(20)},
})
if err != nil {
    log.Fatal(err)
}
for _, row := range funds.Data {
    fmt.Println(row.TokenSymbol, row.ValueUSD.Lexeme, row.HoldersCount)
}
```

### OHLCV and Hyperliquid analytics

```go
bars, err := client.TokenGodMode.TokenOHLCV(ctx, &nansen.TokenOHLCVRequest{
    Chain: nansen.ChainSolana,
    TokenAddress: nansen.StringPtr("YOUR_TOKEN_MINT"),
    Date: &nansen.DateRange{From: "2026-12-01T00:00:00Z", To: "2026-12-02T00:00:00Z"},
    Timeframe: nansen.ResolutionEnum1h,
})
if err != nil {
    log.Fatal(err)
}
if bars.Single != nil {
    fmt.Println(len(bars.Single.Data), bars.Single.Truncated)
}
```

Pass `TokenAddresses` instead for a batch; inspect `bars.Batch.Errors` and
the provider truncation flags before using the response as complete history.
For Hyperliquid, `client.TokenGodMode.PerpPositions`, `PerpTrades` and
`PerpPnLLeaderboard` accept native and documented HIP-3 instrument symbols;
the analytics do not describe Bybit or any other exchange.

New analytics response models use `ExactNumber` for JSON decimal values.
Check `Present` and `Null` before using `Lexeme`. Decimal strings documented
by upstream remain strings. Numeric request filters in the new models use
`ExactNumericRangeFilter` to avoid a float64 conversion.

### API lifecycle (checked 2026-12-31)

- The November 25, 2026 chain retirements are applied; further retirements
  are scheduled for February 1, 2027. Explicit retired or unsupported chains
  return a local validation error, including mixed lists. No chain is silently
  removed or substituted. `ChainRetirementDate` exposes the documented dates;
  support still varies by endpoint. Default/all-chain queries may narrow upstream.
- Current Smart Money Holdings rejects `LabelFund` in either include or exclude
  filters. Historical Fund labels remain available. Dated Smart Trader labels
  may be rejected by live filters after January 15, 2027; use `LabelSmartTrader`
  for current queries, preserving historic label values for point-in-time research.
- The ten graduated historical methods use `/api/v1/` before January 13, 2027.
  Historical token screener, token OHLCV and Smart Money perp flows still use
  their documented beta paths. Fund Holdings and Project Financials are also beta.
- `TokenScreener` supports `include_native_tokens`; prefer `timeframe` instead
  of deprecated `date` and `trader_type` instead of `only_smart_money`.

Sources: [chain retirement](https://docs.nansen.ai/api/changelog/29-10-2026-chain-retirement),
[API migration](https://docs.nansen.ai/api-migration),
[historical v1 migration](https://docs.nansen.ai/api/backtesting-data/historical-v1-migration),
[OpenAPI](https://api.nansen.ai/openapi.json).

## When things go wrong

HTTP error responses come back as an `*nansen.APIError`. Local validation, network and JSON decoding errors are returned separately:

```go
resp, err := client.SmartMoney.Netflow(ctx, req)
if err != nil {
    var apiErr *nansen.APIError
    if errors.As(err, &apiErr) {
        fmt.Println(apiErr.StatusCode)
        fmt.Println(apiErr.Message, apiErr.Code, apiErr.RequestID)
        fmt.Println(apiErr.RawBody)
        fmt.Println(apiErr.Headers.Get("RateLimit-Remaining"))
        if apiErr.RetryAfter != nil {
            fmt.Println("retry after:", *apiErr.RetryAfter)
        }
        if apiErr.RateLimitRemaining != nil {
            fmt.Println("requests remaining:", *apiErr.RateLimitRemaining)
        }
    }
}
```

If you just want to branch on the kind of failure, reach for `errors.Is` and the built-in sentinels:

```go
if errors.Is(err, nansen.ErrCreditLimitReached) { /* budget exhausted; don't immediately retry */ } else if errors.Is(err, nansen.ErrRateLimited) { /* rate limited */ }
if errors.Is(err, nansen.ErrUnauthorized) { /* ... */ }
if errors.Is(err, nansen.ErrNotFound)      { /* ... */ }
```

## About retries

Once you've called `WithRetry`, the client quietly retries a few situations for you:

- **429 Too Many Requests** — except for the explicit API key credit-cap error, it waits according to `Retry-After` or `RateLimit-Reset`/`X-RateLimit-Reset`, and stashes
  `RateLimit-Remaining`/`X-RateLimit-Remaining` on the returned `APIError` in case you want to peek at your remaining
  quota.
- **Transient 5xx responses** — the kind that usually clear up on a second try.
- **Flaky network errors** — unless your context has already been cancelled.

Exponential backoff is capped by your max delay; an explicit provider Retry-After can be longer. One thing worth knowing: your timeout budget (from
`WithTimeout` or a deadline on the context) covers **all** the attempts together, not each one on its own — so you
always stay within the bound you asked for.

## Optional fields and pointer helpers

Optional request fields are pointers, which means `false`, `0`, and empty strings only get sent when you actually mean
them:

```go
req := &nansen.TokenScreenerRequest{
    Chains: []nansen.Chain{nansen.ChainSolana},
    Filters: &nansen.TokenScreenerFilters{
        IncludeStablecoins: nansen.BoolPtr(false),
        MarketCapUSD: &nansen.NumericRangeFilter{
            Min: nansen.Float64Ptr(1_000_000),
            Max: nansen.Float64Ptr(50_000_000),
        },
    },
}
```

To keep that from getting tedious, there are little helpers for the common types:

- `StringPtr(s string) *string`
- `IntPtr(i int) *int`
- `BoolPtr(b bool) *bool`
- `Float64Ptr(f float64) *float64`

## Examples

If you'd rather learn by running something, the [`examples`](examples) directory has a few complete programs:

- [`examples/screener`](examples/screener/main.go) — the token screener with filters and sorting.
- [`examples/profiler`](examples/profiler/main.go) — address balances and DEX trade history.
- [`examples/smart_money`](examples/smart_money/main.go) — Smart Money netflows, holdings, and DEX trades.

Point one at your API key and go:

```bash
NANSEN_API_KEY=your_api_key go run ./examples/screener
```

### Address labels

Use the endpoint-specific `ProfilerLabelsChain` type for labels. The regular endpoint excludes premium labels; use
`AddressPremiumLabels` when those classifications are required.

```go
labels, err := client.Profiler.AddressLabels(ctx, &nansen.ProfilerAddressLabelsRequest{
    Address: "0x0000000000000000000000000000000000000000",
    Chain:   nansen.ProfilerLabelsChainEthereum,
})
if err != nil {
    log.Fatal(err)
}
for _, label := range labels.Data {
    fmt.Println(label.Label)
}
```

### Historical Smart Money holdings

`HistoricalHoldings` is a v1 daily-snapshot endpoint. It is distinct from the `as_of_date` backtesting
endpoint. Its economic fields use `ExactNumber`, preserving the provider's numeric JSON lexeme; check `Present` and
`Null` before reading `Lexeme` when absent, `null`, and zero must remain distinct.

```go
resp, err := client.SmartMoney.HistoricalHoldings(ctx, &nansen.SmartMoneyHistoricalHoldingsRequest{
    DateRange: nansen.DateOnlyRange{From: "2026-09-01", To: "2026-09-30"},
    Chains:    []nansen.SmartMoneyHistoricalHoldingsChain{nansen.HistoricalHoldingsChainEthereum},
})
if err != nil {
    log.Fatal(err)
}
for _, holding := range resp.Data {
    fmt.Printf("%s %s: %s\n", holding.Date, holding.TokenSymbol, holding.ValueUSD.Lexeme)
}
```

### Exact numeric request filters

The legacy `NumericRangeFilter` remains available for compatibility. For filters where a decimal must reach Nansen
without a `float64` conversion, use the additive `Exact…Request` methods and `ExactNumericRangeFilter`. Bounds are
validated JSON-number lexemes; `null` is rejected because the documented range contracts do not support null bounds.

| Exact method | Exact filter type |
| --- | --- |
| `Profiler.AddressCurrentBalanceExact` | `ProfilerAddressBalancesExactFilters` |
| `SmartMoney.NetflowExact` | `SmartMoneyNetflowExactFilters` |
| `SmartMoney.HoldingsExact` | `SmartMoneyHoldingsExactFilters` |
| `SmartMoney.HistoricalHoldingsExact` | `SmartMoneyHistoricalHoldingsExactFilters` |

```go
min, err := nansen.ExactNumberFromLexeme("0.12345678901234567890123456789")
if err != nil {
    log.Fatal(err)
}

resp, err := client.SmartMoney.HoldingsExact(ctx, &nansen.SmartMoneyHoldingsExactRequest{
    Chains: []nansen.Chain{nansen.ChainEthereum},
    Filters: &nansen.SmartMoneyHoldingsExactFilters{
        ValueUSD: &nansen.ExactNumericRangeFilter{Min: min},
    },
})
_ = resp
if err != nil {
    log.Fatal(err)
}
```

The exact current-balance and Smart Money schemas are documented by Nansen under `/api/profiler/address-current-balances`,
`/api/smart-money/netflows`, `/api/smart-money/holdings`, and `/api/smart-money/historical-holdings`.

## Endpoints covered

### Smart Money

- `POST /api/v1/smart-money/netflow`
- `POST /api/v1/smart-money/holdings`
- `POST /api/v1/smart-money/historical-holdings`
- `POST /api/v1/smart-money/dex-trades`

### Token God Mode & Screener

- `POST /api/v1/token-screener`
- `POST /api/v1/tgm/flow-intelligence`
- `POST /api/v1/tgm/who-bought-sold`

### Profiler

- `POST /api/v1/profiler/address/current-balance`
- `POST /api/v1/profiler/address/labels`
- `POST /api/v1/profiler/address/premium-labels`
- `POST /api/v1/profiler/dex-trades`

### Portfolio

- `POST /api/v1/portfolio/defi-holdings`

### Additional analytics methods

The following read-only routes are covered by typed methods, with mock contract
tests for HTTP verb, route, request serialization and response decoding.

| Service | Methods |
| --- | --- |
| Account | Get |
| Funds | Holdings (beta) |
| SmartMoney | PerpTrades, PnLLeaderboard |
| Profiler | PerpPositions, PerpTrades, PerpPnLSummary, AddressTransactions, TransactionLookup |
| TokenGodMode | PerpPositions, PerpTrades, PerpPnLLeaderboard, TokenOHLCV, Transfers, Holders, Flows |
| Perps | Screener, Leaderboard |
| ProjectFinancials | Timeseries, Projects, Ranking, Summary (beta) |
| Historical | HistoricalTransactionLookup, HistoricalTokenDEXTrades, HistoricalTokenWhoBoughtSold, HistoricalTokenPnLLeaderboard, HistoricalTokenTopHolders, HistoricalTokenQuantScores, HistoricalAddressTokenBalances, HistoricalAddressTransactions |
| Historical (beta) | HistoricalTokenOHLCV, HistoricalTokenPerpsFlows, HistoricalTokenScreener |

Existing `HistoricalTokenFlowSummary` and `HistoricalSmartMoneyTokenBalances`
remain unchanged on the stable paths.

The additive analytics models are generated from the official OpenAPI schema
(downloaded 2026-12-31, SHA-256 `645d8f90701cf3487b181d5de525743f4a4db190cc42a0e0322230f4e7298943`).
To regenerate intentionally, download the spec, review the diff and run:

```sh
python3 scripts/generate_analytics.py openapi.json
gofmt -w analytics_*.go
go test ./...
```

## Testing

There's a unit test suite covering the retry/backoff logic, error mapping, and option validation. Run it the usual way:

```bash
go test ./...
```

## License

MIT © Igor Sazonov. See [LICENSE](LICENSE).
