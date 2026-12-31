package nansen

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFundsAndAccountPreserveExactValues(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/account":
			w.Header().Set("X-Nansen-Credits-Remaining", "8589934592.000001")
			if _, err := w.Write([]byte(`{"user_id":"account","plan":"pro","credits_remaining":8589934592}`)); err != nil {
				t.Error(err)
			}
		case "/api/v1beta1/funds/holdings":
			var body map[string]json.RawMessage
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if string(body["filters"]) != `{"value_usd":{"min":10000000000000000.000001}}` {
				t.Errorf("filters=%s", body["filters"])
			}
			if _, err := w.Write([]byte(`{"data":[{"chain":"ethereum","token_address":"0x1","token_symbol":"T","token_sectors":[],"holders_count":1,"token_age_days":30,"value_usd":10000000000000000.000001,"market_cap_usd":null}],"pagination":{}}`)); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unknown path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	var meta ResponseMetadata
	ctx := WithResponseObserver(context.Background(), func(m ResponseMetadata) { meta = m })
	acct, err := c.Account.Get(ctx)
	if err != nil || acct.CreditsRemaining.Lexeme != "8589934592" || meta.CreditsRemaining.Lexeme != "8589934592.000001" {
		t.Fatalf("account=%+v meta=%+v err=%v", acct, meta, err)
	}
	min, err := ExactNumberFromLexeme("10000000000000000.000001")
	if err != nil {
		t.Fatal(err)
	}
	funds, err := c.Funds.Holdings(ctx, &FundsHoldingsRequest{Chains: []Chain{ChainEthereum}, Filters: &FundsHoldingsFilters{ValueUSD: &ExactNumericRangeFilter{Min: min}}})
	if err != nil {
		t.Fatal(err)
	}
	row := funds.Data[0]
	if row.ValueUSD.Lexeme != min.Lexeme || !row.MarketCapUSD.Null || !row.MarketCapUSD.Present || row.ShareOfHoldingsPercent.Present {
		t.Fatalf("row=%+v", row)
	}
}

func TestOHLCVBatchUnionAndTruncation(t *testing.T) {
	var result TokenOHLCVResult
	raw := `{"chain":"solana","timeframe":"1h","tokens":[{"token_address":"token","data":[{"interval_start":"2026-12-01T00:00:00Z","open":0.0000000000000000001,"close":0}]}],"errors":[{"token_address":"missing","reason":"not_found","message":"not found"}],"truncated":true}`
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		t.Fatal(err)
	}
	if result.Single != nil || result.Batch == nil || len(result.Batch.Errors) != 1 || result.Batch.Truncated == nil || !*result.Batch.Truncated || result.Batch.Tokens[0].Data[0].Open.Lexeme != "0.0000000000000000001" || result.Batch.Tokens[0].Data[0].Close.Lexeme != "0" {
		t.Fatalf("%+v", result)
	}
	if err := json.Unmarshal([]byte(`{"chain":"solana","timeframe":"1h","data":[],"token_address":"token"}`), &result); err != nil || result.Single == nil || result.Batch != nil {
		t.Fatalf("single=%+v err=%v", result, err)
	}
	if err := json.Unmarshal([]byte(`{"data":[],"tokens":[]}`), &result); err == nil {
		t.Fatal("ambiguous response accepted")
	}
}

func TestSolanaTransactionLookupFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/transaction-with-token-transfer-lookup" {
			t.Errorf("path=%s", r.URL.Path)
		}
		if _, err := w.Write([]byte(`{"data":[{"chain":"solana","transaction_hash":"signature","receipt_status":1,"signers":["payer"],"fee_native":0.000005,"programs":["program"],"balance_changes":[{"address":"payer","token_symbol":"SOL","amount":-0.123456789}]}]}`)); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	got, err := c.Profiler.TransactionLookup(context.Background(), &TransactionLookupRequest{Chain: ChainSolana, TransactionHash: "signature"})
	if err != nil {
		t.Fatal(err)
	}
	row := got.Data[0]
	if len(row.Signers) != 1 || len(row.Programs) != 1 || row.FeeNative.Lexeme != "0.000005" || row.BalanceChanges[0].Amount.Lexeme != "-0.123456789" {
		t.Fatalf("%+v", row)
	}
}

func TestFlowsAndProjectFinancialsDoNotLoseNullOrSigns(t *testing.T) {
	var flows TGMFlowsResponse
	if err := json.Unmarshal([]byte(`{"data":[{"date":"2026-12-01","bucket_end":"2026-12-02","is_complete":false,"total_outflows_amount":-12.345678901234567890}],"pagination":{}}`), &flows); err != nil {
		t.Fatal(err)
	}
	row := flows.Data[0]
	if row.IsComplete == nil || *row.IsComplete || row.TotalOutflowsAmount.Lexeme != "-12.345678901234567890" || row.TotalOutflowsCount.Present {
		t.Fatalf("%+v", row)
	}
	var totals ProjectFinancialsTimeseriesResponse
	if err := json.Unmarshal([]byte(`{"data":[{"date":"2026-12-01","project_id":"p","project_name":"P","metrics":{"revenue":null,"fees":0,"earnings":-0.25}}],"attribution":{"source":"Token Terminal"}}`), &totals); err != nil {
		t.Fatal(err)
	}
	metrics := totals.Data[0].Metrics
	if !metrics["revenue"].Null || metrics["fees"].Lexeme != "0" || metrics["earnings"].Lexeme != "-0.25" || totals.Attribution == nil || totals.Attribution.Source == nil {
		t.Fatalf("%+v", totals)
	}
}
