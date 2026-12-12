package model

import (
	"encoding/json"
	"fmt"
)

// MarketDay is one date of the whole market, as fetched by twse_daily.py.
type MarketDay struct {
	Date    string `json:"date"`
	Trading bool   `json:"trading"` // false on holidays
	// both exchanges' quotes and valuations are in; not stored
	Complete bool     `json:"complete,omitempty"`
	Taiex    *float64 `json:"taiex"`
	Rows     []DayRow `json:"rows"`
}

// DayRow is one stock on one day. It travels as a JSON array to keep the
// stored history small:
// [code, name, market, open, high, low, close, ref, volume, turnover, pe, yield, pb]
type DayRow struct {
	Code     string
	Name     string
	Market   string // tse or otc
	Open     *float64
	High     *float64
	Low      *float64
	Close    float64
	Ref      *float64 // reference price: previous close adjusted for dividends and splits
	Volume   float64  // board lots (張)
	Turnover float64  // NT$
	PE       *float64
	Yield    *float64 // percent
	PB       *float64
}

func (r DayRow) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{r.Code, r.Name, r.Market, r.Open, r.High, r.Low, r.Close, r.Ref, r.Volume, r.Turnover, r.PE, r.Yield, r.PB})
}

func (r *DayRow) UnmarshalJSON(data []byte) error {
	var raw []json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if len(raw) != 13 {
		return fmt.Errorf("day row has %d fields, want 13", len(raw))
	}
	var closePrice *float64
	targets := []any{&r.Code, &r.Name, &r.Market, &r.Open, &r.High, &r.Low, &closePrice, &r.Ref, &r.Volume, &r.Turnover, &r.PE, &r.Yield, &r.PB}
	for i, t := range targets {
		if err := json.Unmarshal(raw[i], t); err != nil {
			return fmt.Errorf("day row field %d: %w", i, err)
		}
	}
	if closePrice == nil {
		return fmt.Errorf("day row %s has no close", r.Code)
	}
	r.Close = *closePrice
	return nil
}
