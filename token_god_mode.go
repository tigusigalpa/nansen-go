package nansen

import (
	"context"
	"encoding/json"
	"fmt"
)

// TokenGodModeService provides access to Token God Mode and Screener endpoints.
type TokenGodModeService struct {
	client *Client
}

// TokenScreenerTimeframe enumerates the supported screener time windows.
type TokenScreenerTimeframe string

// Timeframe5M through Timeframe30D identify supported token-screener time windows.
const (
	Timeframe5M  TokenScreenerTimeframe = "5m"
	Timeframe10M TokenScreenerTimeframe = "10m"
	Timeframe1H  TokenScreenerTimeframe = "1h"
	Timeframe6H  TokenScreenerTimeframe = "6h"
	Timeframe24H TokenScreenerTimeframe = "24h"
	Timeframe7D  TokenScreenerTimeframe = "7d"
	Timeframe30D TokenScreenerTimeframe = "30d"
)

// TokenScreenerSortField enumerates the sortable fields for the token screener.
type TokenScreenerSortField string

// ScreenerSortChain through ScreenerSortTokenAgeDays are fields sortable by the token screener.
const (
	ScreenerSortChain           TokenScreenerSortField = "chain"
	ScreenerSortTokenAddress    TokenScreenerSortField = "token_address"
	ScreenerSortTokenSymbol     TokenScreenerSortField = "token_symbol"
	ScreenerSortMarketCapUSD    TokenScreenerSortField = "market_cap_usd"
	ScreenerSortVolume          TokenScreenerSortField = "volume"
	ScreenerSortLiquidity       TokenScreenerSortField = "liquidity"
	ScreenerSortNofTraders      TokenScreenerSortField = "nof_traders"
	ScreenerSortNofBuyers       TokenScreenerSortField = "nof_buyers"
	ScreenerSortNofSellers      TokenScreenerSortField = "nof_sellers"
	ScreenerSortNofBuys         TokenScreenerSortField = "nof_buys"
	ScreenerSortNofSells        TokenScreenerSortField = "nof_sells"
	ScreenerSortPriceChange     TokenScreenerSortField = "price_change"
	ScreenerSortPriceUSD        TokenScreenerSortField = "price_usd"
	ScreenerSortNetflow         TokenScreenerSortField = "netflow"
	ScreenerSortBuyVolume       TokenScreenerSortField = "buy_volume"
	ScreenerSortSellVolume      TokenScreenerSortField = "sell_volume"
	ScreenerSortFDV             TokenScreenerSortField = "fdv"
	ScreenerSortFDVMCRatio      TokenScreenerSortField = "fdv_mc_ratio"
	ScreenerSortInflowFDVRatio  TokenScreenerSortField = "inflow_fdv_ratio"
	ScreenerSortOutflowFDVRatio TokenScreenerSortField = "outflow_fdv_ratio"
	ScreenerSortTokenAgeDays    TokenScreenerSortField = "token_age_days"
)

// TokenScreenerFilters limits token-screener results.
type TokenScreenerFilters struct {
	TokenAddress interface{} `json:"token_address,omitempty"`
	TokenSymbol  interface{} `json:"token_symbol,omitempty"`
	// Deprecated: Use TraderType (TraderSmartMoney).
	OnlySmartMoney          *bool               `json:"only_smart_money,omitempty"`
	TraderType              *TraderType         `json:"trader_type,omitempty"`
	Sectors                 []string            `json:"sectors,omitempty"`
	ExcludeSectors          []string            `json:"exclude_sectors,omitempty"`
	TokenAgeDays            *NumericRangeFilter `json:"token_age_days,omitempty"`
	MarketCapUSD            *NumericRangeFilter `json:"market_cap_usd,omitempty"`
	Liquidity               *NumericRangeFilter `json:"liquidity,omitempty"`
	PriceUSD                *NumericRangeFilter `json:"price_usd,omitempty"`
	PriceChange             *NumericRangeFilter `json:"price_change,omitempty"`
	FDV                     *NumericRangeFilter `json:"fdv,omitempty"`
	FDVMCRatio              *NumericRangeFilter `json:"fdv_mc_ratio,omitempty"`
	NofBuyers               *IntegerRangeFilter `json:"nof_buyers,omitempty"`
	NofTraders              *IntegerRangeFilter `json:"nof_traders,omitempty"`
	NofSellers              *IntegerRangeFilter `json:"nof_sellers,omitempty"`
	NofBuys                 *IntegerRangeFilter `json:"nof_buys,omitempty"`
	NofSells                *IntegerRangeFilter `json:"nof_sells,omitempty"`
	BuyVolume               *NumericRangeFilter `json:"buy_volume,omitempty"`
	SellVolume              *NumericRangeFilter `json:"sell_volume,omitempty"`
	Volume                  *NumericRangeFilter `json:"volume,omitempty"`
	Netflow                 *NumericRangeFilter `json:"netflow,omitempty"`
	InflowFDVRatio          *NumericRangeFilter `json:"inflow_fdv_ratio,omitempty"`
	OutflowFDVRatio         *NumericRangeFilter `json:"outflow_fdv_ratio,omitempty"`
	IncludeStablecoins      *bool               `json:"include_stablecoins,omitempty"`
	IncludeNativeTokens     *bool               `json:"include_native_tokens,omitempty"`
	IncludeSmartMoneyLabels []SmartMoneyLabel   `json:"include_smart_money_labels,omitempty"`
	ExcludeSmartMoneyLabels []SmartMoneyLabel   `json:"exclude_smart_money_labels,omitempty"`
}

// TokenScreenerRequest specifies a token-screener query.
type TokenScreenerRequest struct {
	Chains    []Chain                 `json:"chains"`
	Timeframe *TokenScreenerTimeframe `json:"timeframe,omitempty"`
	// Deprecated: Use Timeframe. Date and Timeframe cannot be combined.
	Date       *DateRange            `json:"date,omitempty"`
	Pagination *PaginationRequest    `json:"pagination,omitempty"`
	Filters    *TokenScreenerFilters `json:"filters,omitempty"`
	OrderBy    []SortOrder           `json:"order_by,omitempty"`
}

// TokenScreenerResult contains metrics for a screened token.
type TokenScreenerResult struct {
	Chain               string   `json:"chain"`
	TokenAddress        string   `json:"token_address"`
	TokenSymbol         string   `json:"token_symbol"`
	TokenAgeDays        *float64 `json:"token_age_days,omitempty"`
	TokenAgeHours       *float64 `json:"token_age_hours,omitempty"`
	TokenDeploymentDate *string  `json:"token_deployment_date,omitempty"`
	MarketCapUSD        *float64 `json:"market_cap_usd,omitempty"`
	Liquidity           *float64 `json:"liquidity,omitempty"`
	PriceUSD            *float64 `json:"price_usd,omitempty"`
	PriceChange         *float64 `json:"price_change,omitempty"`
	FDV                 *float64 `json:"fdv,omitempty"`
	FDVMCRatio          *float64 `json:"fdv_mc_ratio,omitempty"`
	NofTraders          *int     `json:"nof_traders,omitempty"`
	NofBuyers           *int     `json:"nof_buyers,omitempty"`
	NofSellers          *int     `json:"nof_sellers,omitempty"`
	NofBuys             *int     `json:"nof_buys,omitempty"`
	NofSells            *int     `json:"nof_sells,omitempty"`
	BuyVolume           *float64 `json:"buy_volume,omitempty"`
	SellVolume          *float64 `json:"sell_volume,omitempty"`
	Volume              *float64 `json:"volume,omitempty"`
	Netflow             *float64 `json:"netflow,omitempty"`
	InflowFDVRatio      *float64 `json:"inflow_fdv_ratio,omitempty"`
	OutflowFDVRatio     *float64 `json:"outflow_fdv_ratio,omitempty"`
}

// TokenScreenerResponse contains paginated token-screener results.
type TokenScreenerResponse struct {
	Data       []TokenScreenerResult `json:"data"`
	Pagination PaginationInfo        `json:"pagination"`
}

// TokenScreener discovers and screens tokens across multiple blockchains.
func (s *TokenGodModeService) TokenScreener(ctx context.Context, req *TokenScreenerRequest) (*TokenScreenerResponse, error) {
	if req != nil {
		if req.Date != nil && req.Timeframe != nil {
			return nil, fmt.Errorf("%w: provide either date or timeframe, not both", ErrValidation)
		}
		// Normalize only the deprecated boolean, retaining documented precedence and
		// never mutating a caller-owned request or filter.
		if req.Filters != nil && req.Filters.OnlySmartMoney != nil {
			cp := *req
			filters := *req.Filters
			if filters.TraderType == nil && *filters.OnlySmartMoney {
				trader := TraderSmartMoney
				filters.TraderType = &trader
			}
			filters.OnlySmartMoney = nil
			cp.Filters = &filters
			req = &cp
		}
	}
	resp := &TokenScreenerResponse{}
	if err := s.client.doRequest(ctx, "POST", "/api/v1/token-screener", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// TGMFlowIntelligenceTimeframe enumerates the supported flow-intelligence windows.
type TGMFlowIntelligenceTimeframe string

// FlowTimeframe5M through FlowTimeframe7D identify supported flow-intelligence time windows.
const (
	FlowTimeframe5M  TGMFlowIntelligenceTimeframe = "5m"
	FlowTimeframe1H  TGMFlowIntelligenceTimeframe = "1h"
	FlowTimeframe6H  TGMFlowIntelligenceTimeframe = "6h"
	FlowTimeframe12H TGMFlowIntelligenceTimeframe = "12h"
	FlowTimeframe1D  TGMFlowIntelligenceTimeframe = "1d"
	FlowTimeframe7D  TGMFlowIntelligenceTimeframe = "7d"
)

// TGMFlowIntelligenceFilters limits flow-intelligence results.
type TGMFlowIntelligenceFilters struct {
	PublicFigureNetFlowUSD  *NumericRangeFilter `json:"public_figure_net_flow_usd,omitempty"`
	PublicFigureAvgFlowUSD  *NumericRangeFilter `json:"public_figure_avg_flow_usd,omitempty"`
	PublicFigureWalletCount *IntegerRangeFilter `json:"public_figure_wallet_count,omitempty"`
	TopPnLNetFlowUSD        *NumericRangeFilter `json:"top_pnl_net_flow_usd,omitempty"`
	TopPnLAvgFlowUSD        *NumericRangeFilter `json:"top_pnl_avg_flow_usd,omitempty"`
	TopPnLWalletCount       *IntegerRangeFilter `json:"top_pnl_wallet_count,omitempty"`
	WhaleNetFlowUSD         *NumericRangeFilter `json:"whale_net_flow_usd,omitempty"`
	WhaleAvgFlowUSD         *NumericRangeFilter `json:"whale_avg_flow_usd,omitempty"`
	WhaleWalletCount        *IntegerRangeFilter `json:"whale_wallet_count,omitempty"`
	SmartTraderNetFlowUSD   *NumericRangeFilter `json:"smart_trader_net_flow_usd,omitempty"`
	SmartTraderAvgFlowUSD   *NumericRangeFilter `json:"smart_trader_avg_flow_usd,omitempty"`
	SmartTraderWalletCount  *IntegerRangeFilter `json:"smart_trader_wallet_count,omitempty"`
	ExchangeNetFlowUSD      *NumericRangeFilter `json:"exchange_net_flow_usd,omitempty"`
	ExchangeAvgFlowUSD      *NumericRangeFilter `json:"exchange_avg_flow_usd,omitempty"`
	ExchangeWalletCount     *IntegerRangeFilter `json:"exchange_wallet_count,omitempty"`
	FreshWalletsNetFlowUSD  *NumericRangeFilter `json:"fresh_wallets_net_flow_usd,omitempty"`
	FreshWalletsAvgFlowUSD  *NumericRangeFilter `json:"fresh_wallets_avg_flow_usd,omitempty"`
	FreshWalletsWalletCount *IntegerRangeFilter `json:"fresh_wallets_wallet_count,omitempty"`
}

// TGMFlowIntelligenceRequest specifies a flow-intelligence query.
type TGMFlowIntelligenceRequest struct {
	Chain        Chain                         `json:"chain"`
	TokenAddress string                        `json:"token_address"`
	Timeframe    *TGMFlowIntelligenceTimeframe `json:"timeframe,omitempty"`
	Filters      *TGMFlowIntelligenceFilters   `json:"filters,omitempty"`
}

// TGMFlowIntelligence contains flow metrics for a token.
type TGMFlowIntelligence struct {
	PublicFigureNetFlowUSD  *float64 `json:"public_figure_net_flow_usd,omitempty"`
	PublicFigureAvgFlowUSD  *float64 `json:"public_figure_avg_flow_usd,omitempty"`
	PublicFigureWalletCount *int     `json:"public_figure_wallet_count,omitempty"`
	TopPnLNetFlowUSD        *float64 `json:"top_pnl_net_flow_usd,omitempty"`
	TopPnLAvgFlowUSD        *float64 `json:"top_pnl_avg_flow_usd,omitempty"`
	TopPnLWalletCount       *int     `json:"top_pnl_wallet_count,omitempty"`
	WhaleNetFlowUSD         *float64 `json:"whale_net_flow_usd,omitempty"`
	WhaleAvgFlowUSD         *float64 `json:"whale_avg_flow_usd,omitempty"`
	WhaleWalletCount        *int     `json:"whale_wallet_count,omitempty"`
	SmartTraderNetFlowUSD   *float64 `json:"smart_trader_net_flow_usd,omitempty"`
	SmartTraderAvgFlowUSD   *float64 `json:"smart_trader_avg_flow_usd,omitempty"`
	SmartTraderWalletCount  *int     `json:"smart_trader_wallet_count,omitempty"`
	ExchangeNetFlowUSD      *float64 `json:"exchange_net_flow_usd,omitempty"`
	ExchangeAvgFlowUSD      *float64 `json:"exchange_avg_flow_usd,omitempty"`
	ExchangeWalletCount     *int     `json:"exchange_wallet_count,omitempty"`
	FreshWalletsNetFlowUSD  *float64 `json:"fresh_wallets_net_flow_usd,omitempty"`
	FreshWalletsAvgFlowUSD  *float64 `json:"fresh_wallets_avg_flow_usd,omitempty"`
	FreshWalletsWalletCount *int     `json:"fresh_wallets_wallet_count,omitempty"`
}

// TGMFlowIntelligenceResponse contains paginated flow-intelligence results.
type TGMFlowIntelligenceResponse struct {
	Data     []TGMFlowIntelligence `json:"data"`
	Warnings []string              `json:"warnings,omitempty"`
}

// FlowIntelligence returns token flow summaries broken down by holder segments.
func (s *TokenGodModeService) FlowIntelligence(ctx context.Context, req *TGMFlowIntelligenceRequest) (*TGMFlowIntelligenceResponse, error) {
	resp := &TGMFlowIntelligenceResponse{}
	if err := s.client.doRequest(ctx, "POST", "/api/v1/tgm/flow-intelligence", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// TGMWhoBoughtSoldSortField enumerates the sortable fields.
type TGMWhoBoughtSoldSortField string

// WhoBoughtSoldSortBoughtVolumeUSD through WhoBoughtSoldSortNetVolumeUSD are sortable fields. Since 2026-10-30
// token_trade_volume and trade_volume_usd are total volume (bought plus sold); the default sort is
// net_token_volume descending.
const (
	WhoBoughtSoldSortBoughtVolumeUSD   TGMWhoBoughtSoldSortField = "bought_volume_usd"
	WhoBoughtSoldSortSoldVolumeUSD     TGMWhoBoughtSoldSortField = "sold_volume_usd"
	WhoBoughtSoldSortTokenTradeVolume  TGMWhoBoughtSoldSortField = "token_trade_volume"
	WhoBoughtSoldSortTradeVolumeUSD    TGMWhoBoughtSoldSortField = "trade_volume_usd"
	WhoBoughtSoldSortBoughtTokenVolume TGMWhoBoughtSoldSortField = "bought_token_volume"
	WhoBoughtSoldSortSoldTokenVolume   TGMWhoBoughtSoldSortField = "sold_token_volume"
	WhoBoughtSoldSortNetTokenVolume    TGMWhoBoughtSoldSortField = "net_token_volume"
	WhoBoughtSoldSortNetVolumeUSD      TGMWhoBoughtSoldSortField = "net_volume_usd"
)

// TGMWhoBoughtSoldFilters limits who-bought-sold results.
type TGMWhoBoughtSoldFilters struct {
	IncludeSmartMoneyLabels []SmartMoneyLabel   `json:"include_smart_money_labels,omitempty"`
	ExcludeSmartMoneyLabels []SmartMoneyLabel   `json:"exclude_smart_money_labels,omitempty"`
	Address                 interface{}         `json:"address,omitempty"`
	AddressLabel            interface{}         `json:"address_label,omitempty"`
	BoughtTokenVolume       *NumericRangeFilter `json:"bought_token_volume,omitempty"`
	SoldTokenVolume         *NumericRangeFilter `json:"sold_token_volume,omitempty"`
	TokenTradeVolume        *NumericRangeFilter `json:"token_trade_volume,omitempty"`
	BoughtVolumeUSD         *NumericRangeFilter `json:"bought_volume_usd,omitempty"`
	SoldVolumeUSD           *NumericRangeFilter `json:"sold_volume_usd,omitempty"`
	TradeVolumeUSD          *NumericRangeFilter `json:"trade_volume_usd,omitempty"`
	NetTokenVolume          *NumericRangeFilter `json:"net_token_volume,omitempty"`
	NetVolumeUSD            *NumericRangeFilter `json:"net_volume_usd,omitempty"`
}

// TGMWhoBoughtSoldRequest specifies a who-bought-sold query.
type TGMWhoBoughtSoldRequest struct {
	Chain        Chain                    `json:"chain"`
	TokenAddress string                   `json:"token_address"`
	BuyOrSell    *BuyOrSell               `json:"buy_or_sell,omitempty"`
	Date         DateRange                `json:"date"` // Zero value uses the API default (last 30 days).
	Pagination   *PaginationRequest       `json:"pagination,omitempty"`
	Filters      *TGMWhoBoughtSoldFilters `json:"filters,omitempty"`
	OrderBy      []SortOrder              `json:"order_by,omitempty"`
}

// TGMWhoBoughtSold contains aggregate trading activity for a token.
type TGMWhoBoughtSold struct {
	Address           string   `json:"address"`
	AddressLabel      *string  `json:"address_label,omitempty"`
	BoughtTokenVolume *float64 `json:"bought_token_volume,omitempty"`
	SoldTokenVolume   *float64 `json:"sold_token_volume,omitempty"`
	TokenTradeVolume  *float64 `json:"token_trade_volume,omitempty"`
	BoughtVolumeUSD   *float64 `json:"bought_volume_usd,omitempty"`
	SoldVolumeUSD     *float64 `json:"sold_volume_usd,omitempty"`
	TradeVolumeUSD    *float64 `json:"trade_volume_usd,omitempty"`
	// NetTokenVolume and NetVolumeUSD are bought minus sold for BUY rows and sold minus bought for SELL rows,
	// the meaning TokenTradeVolume and TradeVolumeUSD had before 2026-10-30; those are now total volume.
	NetTokenVolume *float64 `json:"net_token_volume,omitempty"`
	NetVolumeUSD   *float64 `json:"net_volume_usd,omitempty"`
}

// TGMWhoBoughtSoldResponse contains paginated who-bought-sold results.
type TGMWhoBoughtSoldResponse struct {
	Data       []TGMWhoBoughtSold `json:"data"`
	Pagination PaginationInfo     `json:"pagination"`
}

// WhoBoughtSold returns aggregated summaries of token buyers or sellers.
func (s *TokenGodModeService) WhoBoughtSold(ctx context.Context, req *TGMWhoBoughtSoldRequest) (*TGMWhoBoughtSoldResponse, error) {
	resp := &TGMWhoBoughtSoldResponse{}
	if err := s.client.doRequest(ctx, "POST", "/api/v1/tgm/who-bought-sold", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// MarshalJSON omits a zero DateRange, without changing the existing public field type.
// A partially populated date is sent unchanged so the API can validate it.
func (r TGMWhoBoughtSoldRequest) MarshalJSON() ([]byte, error) {
	type alias TGMWhoBoughtSoldRequest
	var date *DateRange
	if r.Date != (DateRange{}) {
		date = &r.Date
	}
	return json.Marshal(struct {
		alias
		Date *DateRange `json:"date,omitempty"`
	}{alias: alias(r), Date: date})
}
