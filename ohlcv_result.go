package nansen

import (
	"encoding/json"
	"fmt"
)

// TokenOHLCVResult is the documented single-token or batch response union.
// Exactly one of Single and Batch is set on successful decoding.
type TokenOHLCVResult struct {
	Single *TokenOHLCVResponse
	Batch  *TokenOHLCVBatchResponse
	Raw    json.RawMessage
}

func (r *TokenOHLCVResult) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	_, single := fields["data"]
	_, batch := fields["tokens"]
	if single == batch {
		return fmt.Errorf("nansen: expected exactly one of data or tokens in token OHLCV response")
	}
	decoded := TokenOHLCVResult{Raw: append(json.RawMessage(nil), data...)}
	if single {
		decoded.Single = &TokenOHLCVResponse{}
		if err := json.Unmarshal(data, decoded.Single); err != nil {
			return err
		}
	} else {
		decoded.Batch = &TokenOHLCVBatchResponse{}
		if err := json.Unmarshal(data, decoded.Batch); err != nil {
			return err
		}
	}
	*r = decoded
	return nil
}

// MarshalJSON emits the selected documented representation.
func (r TokenOHLCVResult) MarshalJSON() ([]byte, error) {
	if (r.Single == nil) == (r.Batch == nil) {
		return nil, fmt.Errorf("nansen: expected exactly one token OHLCV representation")
	}
	if r.Single != nil {
		return json.Marshal(r.Single)
	}
	return json.Marshal(r.Batch)
}
