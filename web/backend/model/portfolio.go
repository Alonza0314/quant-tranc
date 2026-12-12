package model

import "time"

// Plan is one strategy the user applied, with its share of the capital.
type Plan struct {
	StrategyID    string             `json:"strategyId"`
	AllocationPct float64            `json:"allocationPct"` // percent of the capital
	MaxPositions  int                `json:"maxPositions"`
	Params        map[string]float64 `json:"params"`
}

type Settings struct {
	Capital float64 `json:"capital"` // NT$
	OddLot  bool    `json:"oddLot"`  // allow 零股 (fewer than 1,000 shares)
	Plans   []Plan  `json:"plans"`
}

// Holding is a position the user bought by hand, tied to the strategy that picked it.
type Holding struct {
	ID         string    `json:"id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	StrategyID string    `json:"strategyId"`
	EntryDate  string    `json:"entryDate"` // YYYY-MM-DD
	EntryPrice float64   `json:"entryPrice"`
	Shares     int64     `json:"shares"`
	CreatedAt  time.Time `json:"createdAt"`
}

type RequestHolding struct {
	Code       string  `json:"code" binding:"required"`
	StrategyID string  `json:"strategyId" binding:"required"`
	EntryDate  string  `json:"entryDate" binding:"required"`
	EntryPrice float64 `json:"entryPrice" binding:"required,gt=0"`
	Shares     int64   `json:"shares" binding:"required,gt=0"`
}
