package model

import "time"

// PricePoint is one minute of an index's or a stock's intraday series.
type PricePoint struct {
	Time  string  `json:"time"` // HH:MM, Taipei time
	Value float64 `json:"value"`
}

// MarketIndex is a market index or the near-month TAIEX future.
type MarketIndex struct {
	Code          string       `json:"code"`
	Name          string       `json:"name"`
	Market        string       `json:"market"` // tse, otc or taifex
	Value         *float64     `json:"value"`
	PrevClose     *float64     `json:"prevClose"`
	Open          *float64     `json:"open"`
	High          *float64     `json:"high"`
	Low           *float64     `json:"low"`
	Change        *float64     `json:"change"`
	ChangePercent *float64     `json:"changePercent"`
	Turnover      *float64     `json:"turnover"` // NT$ traded today, only for the two main indexes
	Series        []PricePoint `json:"series"`
	Date          string       `json:"date"`
	Time          string       `json:"time"`
}

type MarketSnapshot struct {
	Indexes []MarketIndex `json:"indexes"`
	Futures *MarketIndex  `json:"futures"`
}

type ResponseMarketOverview struct {
	MarketSnapshot
	MarketOpen     bool      `json:"marketOpen"`
	RefreshSeconds int       `json:"refreshSeconds"`
	FetchedAt      time.Time `json:"fetchedAt"`
}
