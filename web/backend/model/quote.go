package model

import "time"

// Quote is one stock's latest price from the TWSE market information system.
// Prices are nil when the exchange has none yet (e.g. before the open).
type Quote struct {
	Code          string       `json:"code"`
	Name          string       `json:"name"`
	Market        string       `json:"market"` // "tse" listed, "otc" over-the-counter
	Price         *float64     `json:"price"`
	Traded        bool         `json:"traded"` // false: no trade yet today, price is from the order book or yesterday
	PrevClose     *float64     `json:"prevClose"`
	Open          *float64     `json:"open"`
	High          *float64     `json:"high"`
	Low           *float64     `json:"low"`
	Change        *float64     `json:"change"`
	ChangePercent *float64     `json:"changePercent"`
	Volume        int64        `json:"volume"` // board lots (張) traded today
	Bid           *float64     `json:"bid"`
	Ask           *float64     `json:"ask"`
	Bids          []OrderLevel `json:"bids"` // best first
	Asks          []OrderLevel `json:"asks"` // best first
	LimitUp       *float64     `json:"limitUp"`
	LimitDown     *float64     `json:"limitDown"`
	Date          string       `json:"date"` // YYYY-MM-DD
	Time          string       `json:"time"` // HH:MM:SS, Taipei time
}

// OrderLevel is one price level of the five-level order book.
type OrderLevel struct {
	Price  float64 `json:"price"`
	Volume int64   `json:"volume"` // board lots (張)
}

type ResponseQuotes struct {
	Quotes         []Quote   `json:"quotes"`
	NotFound       []string  `json:"notFound"`
	MarketOpen     bool      `json:"marketOpen"`
	RefreshSeconds int       `json:"refreshSeconds"`
	FetchedAt      time.Time `json:"fetchedAt"`
}
