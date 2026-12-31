package nansen

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestDocumentedPnLLeaderboardRequest(t *testing.T) {
	for _, tc := range []struct {
		name      string
		timeframe *SmartMoneyPnlLeaderboardTimeframe
		chains    []Chain
	}{
		{"default7DaysAll", nil, []Chain{ChainAll}},
		{"1Day", leaderboardTimeframePtr(SmartMoneyPnlLeaderboardTimeframe1), []Chain{ChainEthereum, ChainSolana}},
		{"7Days", leaderboardTimeframePtr(SmartMoneyPnlLeaderboardTimeframe7), []Chain{ChainEthereum, ChainSolana}},
		{"30Days", leaderboardTimeframePtr(SmartMoneyPnlLeaderboardTimeframe30), []Chain{ChainEthereum, ChainSolana}},
		{"90Days", leaderboardTimeframePtr(SmartMoneyPnlLeaderboardTimeframe90), []Chain{ChainAll}},
		{"180Days", leaderboardTimeframePtr(SmartMoneyPnlLeaderboardTimeframe180), []Chain{ChainAll}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/api/v1/smart-money/pnl-leaderboard" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				var raw json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
					t.Error(err)
					return
				}
				var fields map[string]json.RawMessage
				if err := json.Unmarshal(raw, &fields); err != nil {
					t.Error(err)
					return
				}
				_, exists := fields["timeframe"]
				if exists != (tc.timeframe != nil) {
					t.Errorf("timeframe presence: %s", raw)
				}
				var body struct {
					Chains    []Chain                            `json:"chains"`
					Timeframe *SmartMoneyPnlLeaderboardTimeframe `json:"timeframe"`
					Filters   struct {
						NTrades struct {
							Min int `json:"min"`
						} `json:"n_trades"`
					} `json:"filters"`
				}
				if err := json.Unmarshal(raw, &body); err != nil {
					t.Errorf("decode request: %v", err)
				}
				if !reflect.DeepEqual(body.Chains, tc.chains) || !reflect.DeepEqual(body.Timeframe, tc.timeframe) || body.Filters.NTrades.Min != 10 {
					t.Errorf("unexpected payload: %+v", body)
				}
				w.Header().Set("Content-Type", "application/json")
				if _, err := fmt.Fprint(w, `{"data":[{"address":"mock","total_pnl_usd":123.4567890123456789,"n_trades":10}],"pagination":{"page":1,"per_page":20,"is_last_page":true}}`); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			c, err := New("test-key", WithBaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			got, err := c.SmartMoney.PnLLeaderboard(context.Background(), &SmartMoneyPnlLeaderboardRequest{
				Chains:     tc.chains,
				Timeframe:  tc.timeframe,
				Filters:    &SmartMoneyPnlLeaderboardFilters{NTrades: &IntegerRangeFilter{Min: IntPtr(10)}},
				Pagination: &PaginationRequest{Page: IntPtr(1), PerPage: IntPtr(20)},
				OrderBy:    []SmartMoneyPnlLeaderboardSortOrder{{Field: SmartMoneyPnlLeaderboardSortFieldTotalPnLUSD, Direction: SortDesc}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Data) != 1 || got.Data[0].TotalPnLUSD.Lexeme != "123.4567890123456789" || !got.Pagination.IsLastPage {
				t.Fatalf("unexpected result %+v", got)
			}
		})
	}
}

func leaderboardTimeframePtr(x SmartMoneyPnlLeaderboardTimeframe) *SmartMoneyPnlLeaderboardTimeframe {
	return &x
}
