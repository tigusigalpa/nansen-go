package nansen

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestDocumentedChainMatrixAndRetirement(t *testing.T) {
	before := time.Date(2027, 1, 31, 23, 59, 59, 0, time.UTC)
	after := before.Add(time.Second)
	cases := []struct {
		path, body string
		now        time.Time
		reject     bool
	}{
		{"/api/v1/smart-money/holdings", `{"chains":["ethereum","ton"]}`, before, true},
		{"/api/v1/smart-money/holdings", `{"chains":["ethereum","arc"]}`, before, false},
		{"/api/v1/smart-money/holdings", `{"chains":["ethereum","arc"]}`, after, true},
		{"/api/v1/smart-money/holdings", `{"chains":["all"]}`, after, false},
		{"/api/v1/profiler/address/current-balance", `{"chain":"near"}`, before, false},
		{"/api/v1/profiler/address/current-balance", `{"chain":"near"}`, after, true},
		{"/api/v1/profiler/address/labels", `{"chain":"hyperliquid"}`, after, false},
		{"/api/v1/tgm/historical-token-flow-summary", `{"chain":"robinhood"}`, before, true},
		{"/api/v1/smart-money/historical-holdings", `{"chains":["monad"]}`, after, true},
		{"/api/v1/token-screener", `{"chains":["hyperliquid"]}`, before, true},
	}
	for _, tc := range cases {
		err := validateRequestChains(tc.path, []byte(tc.body), tc.now)
		if (err != nil) != tc.reject {
			t.Errorf("%s %s at %s: %v", tc.path, tc.body, tc.now, err)
		}
	}
}

func TestFundHoldingsRejectedLocally(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if _, err := w.Write([]byte(`{"data":[],"pagination":{}}`)); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	ctx := context.Background()
	for _, labels := range []struct{ include, exclude []SmartMoneyLabel }{
		{[]SmartMoneyLabel{LabelSmartTrader, LabelFund}, nil},
		{nil, []SmartMoneyLabel{LabelFund}},
	} {
		_, err := c.SmartMoney.Holdings(ctx, &SmartMoneyHoldingsRequest{Chains: []Chain{ChainEthereum}, Filters: &SmartMoneyHoldingsFilters{IncludeSmartMoneyLabels: labels.include, ExcludeSmartMoneyLabels: labels.exclude}})
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("ordinary: %v", err)
		}
		_, err = c.SmartMoney.HoldingsExact(ctx, &SmartMoneyHoldingsExactRequest{Chains: []Chain{ChainEthereum}, Filters: &SmartMoneyHoldingsExactFilters{IncludeSmartMoneyLabels: labels.include, ExcludeSmartMoneyLabels: labels.exclude}})
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("exact: %v", err)
		}
	}
	if requests.Load() != 0 {
		t.Fatal("invalid holdings request was sent")
	}
	// Historical Fund labels must still be forwarded.
	_, err := c.SmartMoney.HistoricalHoldings(ctx, &SmartMoneyHistoricalHoldingsRequest{DateRange: DateOnlyRange{From: "2026-08-01"}, Chains: []SmartMoneyHistoricalHoldingsChain{HistoricalHoldingsChainEthereum}, Filters: &SmartMoneyHistoricalHoldingsFilters{IncludeSmartMoneyLabels: []HistoricalSmartMoneyFilterType{HistoricalLabelFund}}})
	if err != nil || requests.Load() != 1 {
		t.Fatalf("historical fund: %v requests=%d", err, requests.Load())
	}
}

func TestScreenerMigrationAndOptionalDate(t *testing.T) {
	bodies := make(chan map[string]json.RawMessage, 3)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		bodies <- body
		if _, err := w.Write([]byte(`{"data":[],"pagination":{}}`)); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	tf := Timeframe24H
	req := &TokenScreenerRequest{Chains: []Chain{ChainEthereum}, Timeframe: &tf, Filters: &TokenScreenerFilters{OnlySmartMoney: BoolPtr(true), IncludeNativeTokens: BoolPtr(false)}}
	if _, err := c.TokenGodMode.TokenScreener(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	var filters map[string]json.RawMessage
	if err := json.Unmarshal((<-bodies)["filters"], &filters); err != nil {
		t.Fatal(err)
	}
	if string(filters["trader_type"]) != `"sm"` || string(filters["include_native_tokens"]) != "false" || filters["only_smart_money"] != nil || req.Filters.OnlySmartMoney == nil {
		t.Fatalf("bad migration: %v", filters)
	}
	req.Date = &DateRange{From: "2026-12-01", To: "2026-12-02"}
	if _, err := c.TokenGodMode.TokenScreener(context.Background(), req); !errors.Is(err, ErrValidation) {
		t.Fatalf("dual date/timeframe: %v", err)
	}
	for _, date := range []DateRange{{}, {From: "2026-12-01", To: "2026-12-02"}} {
		if _, err := c.TokenGodMode.WhoBoughtSold(context.Background(), &TGMWhoBoughtSoldRequest{Chain: ChainEthereum, TokenAddress: "0xabc", Date: date}); err != nil {
			t.Fatal(err)
		}
		got := (<-bodies)["date"]
		if (len(got) == 0) != (date == (DateRange{})) {
			t.Fatalf("date=%s", got)
		}
	}
}

func TestStructuredErrorAndCreditsAreNotRetried(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("X-Nansen-Credits-Used", "0")
		w.Header().Set("X-Nansen-Credits-Cost", "5")
		w.WriteHeader(http.StatusTooManyRequests)
		if _, err := w.Write([]byte(`{"code":"api_key_credit_limit_reached","message":"limit reached","request_id":"r1","param":"chain","doc_url":"https://docs.nansen.ai","retry_after":2}`)); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv, WithRetry(2, time.Millisecond, time.Millisecond))
	var receipts []ResponseMetadata
	ctx := WithResponseObserver(context.Background(), func(m ResponseMetadata) { receipts = append(receipts, m) })
	err := c.doRequest(ctx, http.MethodGet, "/test", nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !errors.Is(err, ErrCreditLimitReached) || !errors.Is(err, ErrRateLimited) {
		t.Fatalf("%v", err)
	}
	if apiErr.Message != "limit reached" || apiErr.RequestID != "r1" || apiErr.Param != "chain" || apiErr.DocURL == "" || apiErr.RetryAfter == nil || *apiErr.RetryAfter != 2*time.Second || requests.Load() != 1 {
		t.Fatalf("%+v requests=%d", apiErr, requests.Load())
	}
	if len(receipts) != 1 || receipts[0].CreditsUsed.Lexeme != "0" || receipts[0].CreditsCost.Lexeme != "5" {
		t.Fatalf("receipts: %+v", receipts)
	}
}

func TestSuccessfulResponseMetadataIsPerAttempt(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Nansen-Credits-Remaining", "12345678901.000001")
		w.Header().Set("X-Nansen-Credits-Used", "0.125")
		w.Header().Set("Sunset", "Fri, 01 Jan 2027 00:00:00 GMT")
		w.Header().Set("Warning", "299 - deprecated")
		w.Header().Set("X-Request-Id", "request")
		if _, err := w.Write([]byte(`{}`)); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	var receipt ResponseMetadata
	ctx := WithResponseObserver(context.Background(), func(m ResponseMetadata) { receipt = m; m.Headers.Set("X-Request-Id", "changed") })
	var out map[string]any
	if err := c.doRequest(ctx, http.MethodGet, "/test", nil, &out); err != nil {
		t.Fatal(err)
	}
	if receipt.CreditsRemaining.Lexeme != "12345678901.000001" || receipt.CreditsUsed.Lexeme != "0.125" || receipt.CreditsCost.Present || receipt.RequestID != "request" || receipt.Sunset == "" || receipt.Warning == "" || receipt.Attempt != 1 {
		t.Fatalf("%+v", receipt)
	}
}
