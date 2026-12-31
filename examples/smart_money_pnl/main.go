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
		Chains:    []nansen.Chain{nansen.ChainEthereum, nansen.ChainSolana},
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
