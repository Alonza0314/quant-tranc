package model

import "time"

// DailyBar is one trading day of a stock.
type DailyBar struct {
	Date   string  `json:"date"` // YYYY-MM-DD
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"` // board lots (張)
}

// Valuation is the exchange's daily P/E, dividend yield and P/B.
type Valuation struct {
	Date          string   `json:"date"`
	PE            *float64 `json:"pe"`
	DividendYield *float64 `json:"dividendYield"` // percent
	PB            *float64 `json:"pb"`
}

// CompanyProfile holds company facts; ETFs and other funds have none.
type CompanyProfile struct {
	FullName  string   `json:"fullName"`
	Chairman  string   `json:"chairman"`
	ListedOn  *string  `json:"listedOn"`
	FoundedOn *string  `json:"foundedOn"`
	Capital   *float64 `json:"capital"` // paid-in capital, NT$
	Website   string   `json:"website"`
	Address   string   `json:"address"`
}

// StockDetail is what the detail script prints for one stock.
type StockDetail struct {
	Found     bool            `json:"found"`
	Code      string          `json:"code"`
	Name      string          `json:"name"`
	Market    string          `json:"market"`
	Industry  string          `json:"industry"`
	Daily     []DailyBar      `json:"daily"`
	Valuation *Valuation      `json:"valuation"`
	Profile   *CompanyProfile `json:"profile"`
}

type ResponseStockDetail struct {
	Code      string          `json:"code"`
	Name      string          `json:"name"`
	Market    string          `json:"market"`
	Industry  string          `json:"industry"`
	Daily     []DailyBar      `json:"daily"`
	Valuation *Valuation      `json:"valuation"`
	Profile   *CompanyProfile `json:"profile"`
	FetchedAt time.Time       `json:"fetchedAt"`
}

// StockIntraday is what the intraday script prints.
type StockIntraday struct {
	Date   string       `json:"date"`
	Series []PricePoint `json:"series"`
}

type ResponseStockIntraday struct {
	Code           string       `json:"code"`
	Date           string       `json:"date"`
	PrevClose      *float64     `json:"prevClose"`
	Series         []PricePoint `json:"series"`
	MarketOpen     bool         `json:"marketOpen"`
	RefreshSeconds int          `json:"refreshSeconds"`
	FetchedAt      time.Time    `json:"fetchedAt"`
}
