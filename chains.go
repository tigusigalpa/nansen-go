package nansen

import (
	"encoding/json"
	"fmt"
	"time"
)

// Supported chain values are endpoint-specific, from Nansen OpenAPI checked
// 2026-12-31. The retirement schedule additionally applies to all named chains.
// Do not use any of these sets to silently filter a mixed-chain request.
var endpointChains = map[string][]string{
	"/api/v1/profiler/address/current-balance":      {"all", "arbitrum", "arc", "avalanche", "base", "bitcoin", "bnb", "ethereum", "hyperevm", "injective", "iotaevm", "linea", "mantle", "mantra", "monad", "near", "optimism", "polygon", "robinhood", "sei", "solana", "starknet", "sui", "tron"},
	"/api/v1/profiler/address/labels":               {"all", "arbitrum", "arc", "avalanche", "base", "bnb", "ethereum", "hyperevm", "hyperliquid", "iotaevm", "linea", "mantle", "monad", "optimism", "polygon", "robinhood", "sei", "solana", "tron"},
	"/api/v1/profiler/address/premium-labels":       {"all", "arbitrum", "arc", "avalanche", "base", "bnb", "ethereum", "hyperevm", "hyperliquid", "iotaevm", "linea", "mantle", "monad", "optimism", "polygon", "robinhood", "sei", "solana", "tron"},
	"/api/v1/profiler/dex-trades":                   {"arbitrum", "arc", "avalanche", "base", "bnb", "ethereum", "hyperevm", "injective", "iotaevm", "linea", "mantle", "mantra", "monad", "near", "optimism", "polygon", "robinhood", "sei", "solana", "starknet", "sui", "tron"},
	"/api/v1/smart-money/dex-trades":                {"all", "arbitrum", "arc", "avalanche", "base", "bnb", "ethereum", "hyperevm", "iotaevm", "linea", "mantle", "monad", "optimism", "polygon", "robinhood", "sei", "solana"},
	"/api/v1/smart-money/historical-holdings":       {"arc", "base", "bnb", "ethereum", "monad", "robinhood", "solana"},
	"/api/v1/smart-money/historical-token-balances": {"all", "arbitrum", "arc", "avalanche", "base", "bnb", "ethereum", "hyperevm", "iotaevm", "linea", "mantle", "monad", "optimism", "polygon", "robinhood", "sei", "solana"},
	"/api/v1/smart-money/holdings":                  {"all", "arbitrum", "arc", "avalanche", "base", "bnb", "ethereum", "hyperevm", "iotaevm", "linea", "mantle", "monad", "optimism", "polygon", "robinhood", "sei", "solana"},
	"/api/v1/smart-money/netflow":                   {"all", "arbitrum", "arc", "avalanche", "base", "bnb", "ethereum", "hyperevm", "iotaevm", "linea", "mantle", "monad", "optimism", "polygon", "robinhood", "sei", "solana"},
	"/api/v1/tgm/flow-intelligence":                 {"arbitrum", "arc", "avalanche", "base", "bnb", "ethereum", "hyperevm", "injective", "linea", "mantle", "mantra", "monad", "near", "optimism", "polygon", "robinhood", "sei", "solana", "starknet", "sui", "tron"},
	"/api/v1/tgm/historical-token-flow-summary":     {"base", "bnb", "ethereum", "solana"},
	"/api/v1/tgm/who-bought-sold":                   {"arbitrum", "arc", "avalanche", "base", "bnb", "ethereum", "hyperevm", "hyperliquid", "injective", "iotaevm", "linea", "mantle", "mantra", "monad", "near", "optimism", "polygon", "robinhood", "sei", "solana", "starknet", "sui", "tron"},
	"/api/v1/token-screener":                        {"arbitrum", "arc", "avalanche", "base", "bitcoin", "bnb", "citrea", "ethereum", "hyperevm", "injective", "iotaevm", "linea", "mantle", "mantra", "monad", "near", "optimism", "polygon", "robinhood", "sei", "solana", "starknet", "sui", "tron"},
}

var retirementNovember2026 = time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
var retirementFebruary2027 = time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)

func retirementDate(chain string) (time.Time, bool) {
	switch chain {
	case "algorand", "aptos", "chiliz", "gravity", "katana", "stacks", "viction", "ton", "sonic", "plasma", "bitlayer":
		return retirementNovember2026, true
	case "arbitrum", "arc", "avalanche", "bitcoin", "citrea", "hyperevm", "injective", "iotaevm", "linea", "mantle", "mantra", "metis", "monad", "near", "optimism", "polygon", "sei", "starknet", "stellar", "sui", "tron":
		return retirementFebruary2027, true
	default:
		return time.Time{}, false
	}
}

// ChainRetirementDate reports the announced UTC calendar date for a chain.
// A false result does not imply the chain is supported by any endpoint.
func ChainRetirementDate(chain Chain) (time.Time, bool) {
	return retirementDate(string(chain))
}

func validateRequestChains(path string, body []byte, now time.Time) error {
	allowed, ok := endpointChains[path]
	if !ok {
		allowed, ok = analyticsEndpointChains[path]
	}
	if !ok || len(body) == 0 {
		return nil
	}
	// Chain fields are strings or lists of strings in these documented schemas.
	var fields struct {
		Chain  string   `json:"chain"`
		Chains []string `json:"chains"`
	}
	if err := json.Unmarshal(body, &fields); err != nil {
		return err
	}
	chains := fields.Chains
	if fields.Chain != "" {
		chains = append(chains, fields.Chain)
	}
	for _, chain := range chains {
		if date, retired := retirementDate(chain); retired && !now.Before(date) {
			return fmt.Errorf("%w: chain %q retired on %s for %s", ErrValidation, chain, date.Format("2006-01-02"), path)
		}
		found := false
		for _, candidate := range allowed {
			if chain == candidate {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("%w: chain %q is not supported by %s", ErrValidation, chain, path)
		}
	}
	return nil
}
