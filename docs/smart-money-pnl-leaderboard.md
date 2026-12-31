# Smart Money PnL Leaderboard

Available in `nansen-go` v1.3.0 and later. Use
`client.SmartMoney.PnLLeaderboard(ctx, *nansen.SmartMoneyPnlLeaderboardRequest)`
to retrieve ranked Smart Money wallets using
`POST /api/v1/smart-money/pnl-leaderboard`.

## Timeframe

`Timeframe` is an optional pointer to `nansen.SmartMoneyPnlLeaderboardTimeframe`,
an integer (number of days), **not** a string such as "30d" and not a
`DateRange`. When omitted (nil), Nansen defaults to 7 days.

| Go constant | JSON value |
| --- | ---: |
| `nansen.SmartMoneyPnlLeaderboardTimeframe1` | 1 |
| `nansen.SmartMoneyPnlLeaderboardTimeframe7` | 7 |
| `nansen.SmartMoneyPnlLeaderboardTimeframe30` | 30 |
| `nansen.SmartMoneyPnlLeaderboardTimeframe90` | 90 |
| `nansen.SmartMoneyPnlLeaderboardTimeframe180` | 180 |

Take the address of a local variable holding the selected constant, e.g.
`tf := nansen.SmartMoneyPnlLeaderboardTimeframe30`, then `Timeframe: &tf`.

## Chains

`Chains` is a required slice of `nansen.Chain` values serialized as a JSON
array of chain identifiers. To query all supported chains use
`[]nansen.Chain{nansen.ChainAll}` (JSON: `["all"]`). To select specific
networks use, for example,
`[]nansen.Chain{nansen.ChainEthereum, nansen.ChainSolana}` (JSON:
`["ethereum","solana"]`). Do not use an empty slice, a comma-separated
string, or a chain supported only by a different endpoint.

The endpoint's chain enum as of December 31, 2026 is:
`all`, `arbitrum`, `arc`, `avalanche`, `base`, `bnb`, `ethereum`,
`hyperevm`, `iotaevm`, `linea`, `mantle`, `monad`, `optimism`,
`polygon`, `robinhood`, `sei`, `solana`.

Nansen's announced February 1, 2027 chain retirement narrows this endpoint
to `base`, `bnb`, `ethereum`, `robinhood` and `solana` (plus `all`).
The SDK rejects explicitly retired or unsupported chains, including mixed
lists. The scope of `all` changes upstream; it is not a fixed historical
cohort. NEAR and Hyperliquid are not in this leaderboard's chain enum.

## Go request example

Get the top wallets on Ethereum and Solana over 30 days, filtered by at
least 10 trades and sorted by total PnL. The full runnable program is in
[`examples/smart_money_pnl/main.go`](../examples/smart_money_pnl/main.go).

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
    client, err := nansen.New(os.Getenv("NANSEN_API_KEY"))
    if err != nil {
        log.Fatal(err)
    }
    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()

    tf := nansen.SmartMoneyPnlLeaderboardTimeframe30
    resp, err := client.SmartMoney.PnLLeaderboard(ctx, &nansen.SmartMoneyPnlLeaderboardRequest{
        Chains: []nansen.Chain{nansen.ChainEthereum, nansen.ChainSolana},
        Timeframe: &tf,
        Filters: &nansen.SmartMoneyPnlLeaderboardFilters{
            NTrades: &nansen.IntegerRangeFilter{Min: nansen.IntPtr(10)},
        },
        Pagination: &nansen.PaginationRequest{Page: nansen.IntPtr(1), PerPage: nansen.IntPtr(20)},
        OrderBy: []nansen.SmartMoneyPnlLeaderboardSortOrder{
            {Field: nansen.SmartMoneyPnlLeaderboardSortFieldTotalPnLUSD, Direction: nansen.SortDesc},
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    for _, row := range resp.Data {
        fmt.Printf("%s: PnL $%s (%d trades)\n", row.Address, row.TotalPnLUSD.Lexeme, row.NTrades)
    }
}
```

The example requires a valid Nansen API key in the `NANSEN_API_KEY`
environment variable and consumes credits when run against the live API:

```sh
go run ./examples/smart_money_pnl
```

The equivalent request payload is:

```json
{
  "chains": ["ethereum", "solana"],
  "timeframe": 30,
  "filters": {"n_trades": {"min": 10}},
  "pagination": {"page": 1, "per_page": 20},
  "order_by": [{"field": "total_pnl_usd", "direction": "DESC"}]
}
```

## Interpretation

- Each row is a wallet's aggregate PnL over the selected window; Nansen
  only includes wallets with positive total PnL and at least three trades.
  The rankings therefore have a positive-PnL selection bias and are not
  an unbiased account sample or a trading signal.
- `TotalPnLUSD` combines realized and unrealized PnL. For the response's
  exact numeric values, use `Present`, `Null` and `Lexeme`.
- Default ordering is descending total PnL. Pagination is 1-based; inspect
  `resp.Pagination.IsLastPage` before requesting another page.
- Current Smart Money does not include Fund wallets. For Fund portfolios,
  use `client.Funds.Holdings`; historical labels are a separate cohort.
- For Hyperliquid perpetual PnL, use the appropriate perpetual analytics
  methods instead of treating this as a perpetual leaderboard.

Official references: [Nansen Smart Money PnL Leaderboard](https://docs.nansen.ai/api/smart-money/pnl-leaderboard)
and [chain retirement schedule](https://docs.nansen.ai/api/changelog/29-10-2026-chain-retirement).
