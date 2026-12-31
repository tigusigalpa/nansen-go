package nansen

// StringPtr returns a pointer to s.
func StringPtr(s string) *string { return &s }

// IntPtr returns a pointer to i.
func IntPtr(i int) *int { return &i }

// BoolPtr returns a pointer to b.
func BoolPtr(b bool) *bool { return &b }

// Float64Ptr returns a pointer to f.
func Float64Ptr(f float64) *float64 { return &f }

// Chain identifies a blockchain network. Support varies by endpoint and date.
type Chain string

// Chain constants include current and legacy values for source compatibility.
const (
	ChainAll Chain = "all"
	// Deprecated: Nansen retires Arc on 2027-02-01.
	ChainArc       Chain = "arc"
	ChainRobinhood Chain = "robinhood"
	// Deprecated: Nansen retires Stellar on 2027-02-01.
	ChainStellar Chain = "stellar"
	// Deprecated: Nansen retires Metis on 2027-02-01.
	ChainMetis Chain = "metis"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainArbitrum Chain = "arbitrum"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainAvalanche Chain = "avalanche"
	ChainBase      Chain = "base"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainBitcoin Chain = "bitcoin"
	ChainBNB     Chain = "bnb"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainCitrea   Chain = "citrea"
	ChainEthereum Chain = "ethereum"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainHyperEVM    Chain = "hyperevm"
	ChainHyperliquid Chain = "hyperliquid"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainInjective Chain = "injective"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainIotaEVM Chain = "iotaevm"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainLinea Chain = "linea"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainMantle Chain = "mantle"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainMantra Chain = "mantra"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainMonad Chain = "monad"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainNear Chain = "near"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainOptimism Chain = "optimism"
	// Deprecated: Nansen retired this chain on 2026-11-25.
	ChainPlasma Chain = "plasma"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainPolygon Chain = "polygon"
	// Deprecated: Not in the current Nansen endpoint chain schemas.
	ChainRonin Chain = "ronin"
	// Deprecated: Not in the current Nansen endpoint chain schemas.
	ChainScroll Chain = "scroll"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainSei    Chain = "sei"
	ChainSolana Chain = "solana"
	// Deprecated: Nansen retired this chain on 2026-11-25.
	ChainSonic Chain = "sonic"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainStarknet Chain = "starknet"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainSui Chain = "sui"
	// Deprecated: Nansen retired this chain on 2026-11-25.
	ChainTon Chain = "ton"
	// Deprecated: Nansen retires this chain on 2027-02-01.
	ChainTron Chain = "tron"
)

// SortDirection controls ordering of result sets.
type SortDirection string

// SortAsc and SortDesc define result ordering directions.
const (
	SortAsc  SortDirection = "ASC"
	SortDesc SortDirection = "DESC"
)

// SortOrder describes a single field/direction pair.
type SortOrder struct {
	Field     string        `json:"field"`
	Direction SortDirection `json:"direction"`
}

// PaginationRequest controls paging. Pointer fields are omitted when nil so
// that the API applies its own defaults.
type PaginationRequest struct {
	Page    *int `json:"page,omitempty"`
	PerPage *int `json:"per_page,omitempty"`
}

// PaginationInfo is returned with paginated responses.
type PaginationInfo struct {
	Page       int  `json:"page"`
	PerPage    int  `json:"per_page"`
	IsLastPage bool `json:"is_last_page"`
}

// DateRange is an explicit ISO-8601 interval.
type DateRange struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// NumericRangeFilter filters numeric values by inclusive min/max bounds.
type NumericRangeFilter struct {
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
}

// IntegerRangeFilter filters integer values by inclusive min/max bounds.
type IntegerRangeFilter struct {
	Min *int `json:"min,omitempty"`
	Max *int `json:"max,omitempty"`
}

// SmartMoneyLabel filters smart-money cohorts.
type SmartMoneyLabel string

// LabelFund through LabelSmartHLPerpsTrader identify smart-money cohorts.
const (
	// Deprecated: Funds left the Smart Money cohort on 2026-09-09. Current Smart Money Holdings
	// rejects Fund since 2026-12-23; other legacy live filters may reject it after 2027-01-27.
	// Use Funds.Holdings for current fund portfolios and HistoricalLabelFund for historical snapshots.
	// Other endpoints, including Hyperliquid analytics, may still accept Fund.
	LabelFund        SmartMoneyLabel = "Fund"
	LabelSmartTrader SmartMoneyLabel = "Smart Trader"
	// Deprecated: Use LabelSmartTrader for current cohorts; dated labels may be rejected after 2027-01-15.
	Label30DSmartTrader SmartMoneyLabel = "30D Smart Trader"
	// Deprecated: Use LabelSmartTrader for current cohorts; dated labels may be rejected after 2027-01-15.
	Label90DSmartTrader SmartMoneyLabel = "90D Smart Trader"
	// Deprecated: Use LabelSmartTrader for current cohorts; dated labels may be rejected after 2027-01-15.
	Label180DSmartTrader    SmartMoneyLabel = "180D Smart Trader"
	LabelSmartHLPerpsTrader SmartMoneyLabel = "Smart HL Perps Trader"
	// The additional labels below are supported by selected label filters, not every Smart Money endpoint.
	LabelPublicFigure        SmartMoneyLabel = "Public Figure"
	LabelExchange            SmartMoneyLabel = "Exchange"
	LabelWhale               SmartMoneyLabel = "Whale"
	LabelBananaGunBotUser    SmartMoneyLabel = "BananaGun Bot User"
	LabelTopMaestroBotUser   SmartMoneyLabel = "Top Maestro Bot User"
	LabelTopBananaGunBotUser SmartMoneyLabel = "Top BananaGun Bot User"
	LabelMaestroBotUser      SmartMoneyLabel = "Maestro Bot User"
	LabelEarlyMAGICMiner     SmartMoneyLabel = "Early MAGIC Miner"
	LabelFirstMoverLP        SmartMoneyLabel = "First Mover LP"
	LabelFirstMoverStaking   SmartMoneyLabel = "First Mover Staking"
	LabelProfitableLP        SmartMoneyLabel = "Profitable LP"
)

// TraderType filters the cohort of traders for the token screener.
type TraderType string

// TraderAll through TraderPredictedWinner identify token-screener trader cohorts.
const (
	TraderAll                   TraderType = "all"
	TraderSmartMoney            TraderType = "sm"
	TraderWhale                 TraderType = "whale"
	TraderPublicFigure          TraderType = "public_figure"
	TraderTrending              TraderType = "trending"
	TraderConsistentPerpsWinner TraderType = "consistent_perps_winner"
	TraderHighWinrateHLPerps    TraderType = "high_winrate_hl_perps_trader"
	TraderPredictedWinner       TraderType = "predicted_winner"
)

// BuyOrSell controls the trade direction for who-bought-sold queries.
type BuyOrSell string

// Buy and Sell identify the direction of a trade.
const (
	Buy  BuyOrSell = "BUY"
	Sell BuyOrSell = "SELL"
)

// PositionType describes the role of a DeFi token position.
type PositionType string

// PositionDeposit through PositionMixed identify DeFi position roles.
const (
	PositionDeposit PositionType = "deposit"
	PositionStake   PositionType = "stake"
	PositionBorrow  PositionType = "borrow"
	PositionMixed   PositionType = "mixed"
)
