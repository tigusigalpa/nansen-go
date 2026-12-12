package nansen

import (
	"encoding/json"
	"strings"
	"testing"
)

// Since 2026-10-30 trade_volume_usd is total volume and the net volume moved to net_* fields.
func TestWhoBoughtSoldNetVolumeFields(t *testing.T) {
	var row TGMWhoBoughtSold
	body := `{"address":"0x1","bought_volume_usd":120694,"sold_volume_usd":118540,"trade_volume_usd":239234,"net_volume_usd":2154,"net_token_volume":5}`
	if err := json.Unmarshal([]byte(body), &row); err != nil {
		t.Fatal(err)
	}
	if row.TradeVolumeUSD == nil || *row.TradeVolumeUSD != 239234 || row.NetVolumeUSD == nil || *row.NetVolumeUSD != 2154 ||
		row.NetTokenVolume == nil || *row.NetTokenVolume != 5 {
		t.Fatalf("decoded %+v", row)
	}
	req := TGMWhoBoughtSoldRequest{
		Filters: &TGMWhoBoughtSoldFilters{NetVolumeUSD: &NumericRangeFilter{Min: Float64Ptr(1000)}},
		OrderBy: []SortOrder{{Field: string(WhoBoughtSoldSortNetTokenVolume), Direction: SortDesc}},
	}
	out, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"net_volume_usd":{"min":1000}`, `"field":"net_token_volume"`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("request %s lacks %s", out, want)
		}
	}
}
