package model

// StrategyParam is one tunable number of a strategy.
type StrategyParam struct {
	Key     string  `json:"key"`
	Label   string  `json:"label"`
	Unit    string  `json:"unit"`
	Help    string  `json:"help"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Step    float64 `json:"step"`
	Default float64 `json:"default"`
}

type StrategySource struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type StrategyInfo struct {
	ID       string           `json:"id"`
	Name     string           `json:"name"`
	Category string           `json:"category"`
	Summary  string           `json:"summary"`
	Fits     string           `json:"fits"`
	Risks    string           `json:"risks"`
	Sources  []StrategySource `json:"sources"`
	Params   []StrategyParam  `json:"params"`
	Rules    []string         `json:"rules"` // with the default params
}

type ResponseStrategies struct {
	Strategies []StrategyInfo `json:"strategies"`
}

// Metric is one number behind a pick, shown to the user as its reason.
type Metric struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type RequestSimulate struct {
	Params       map[string]float64 `json:"params"`
	Capital      float64            `json:"capital" binding:"required,gt=0"`
	MaxPositions int                `json:"maxPositions" binding:"required,gte=1,lte=50"`
	OddLot       bool               `json:"oddLot"`
	Days         int                `json:"days" binding:"required,gte=20"` // trading days to simulate
}

type EquityPoint struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

type SimTrade struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	EntryDate   string  `json:"entryDate"`
	EntryPrice  float64 `json:"entryPrice"`
	ExitDate    string  `json:"exitDate"` // empty while still held at the end
	ExitPrice   float64 `json:"exitPrice"`
	Shares      float64 `json:"shares"`
	Return      float64 `json:"return"` // after costs, dividends included
	HoldDays    int     `json:"holdDays"`
	EntryReason string  `json:"entryReason"`
	ExitReason  string  `json:"exitReason"`
}

type SimMetrics struct {
	TotalReturn          float64 `json:"totalReturn"`
	CAGR                 float64 `json:"cagr"`
	MaxDrawdown          float64 `json:"maxDrawdown"`
	Sharpe               float64 `json:"sharpe"`
	WinRate              float64 `json:"winRate"`
	Trades               int     `json:"trades"`
	AvgHoldDays          float64 `json:"avgHoldDays"`
	Exposure             float64 `json:"exposure"` // average share of equity invested
	Costs                float64 `json:"costs"`    // fees and tax paid, NT$
	BenchmarkReturn      float64 `json:"benchmarkReturn"`
	BenchmarkCAGR        float64 `json:"benchmarkCagr"`
	BenchmarkMaxDrawdown float64 `json:"benchmarkMaxDrawdown"`
}

type SimResult struct {
	StartDate string        `json:"startDate"`
	EndDate   string        `json:"endDate"`
	Equity    []EquityPoint `json:"equity"`
	Benchmark []EquityPoint `json:"benchmark"` // buying 0050 with the same capital
	Metrics   SimMetrics    `json:"metrics"`
	Trades    []SimTrade    `json:"trades"` // newest first, open positions included
}

type ResponseSimulate struct {
	Rules  []string  `json:"rules"`
	Result SimResult `json:"result"`
}

type BuyRecommendation struct {
	StrategyID   string   `json:"strategyId"`
	StrategyName string   `json:"strategyName"`
	Code         string   `json:"code"`
	Name         string   `json:"name"`
	Market       string   `json:"market"`
	Close        float64  `json:"close"`
	Reason       string   `json:"reason"`
	Metrics      []Metric `json:"metrics"`
	Shares       int64    `json:"shares"` // suggested; 0 when the budget is too small
	Amount       float64  `json:"amount"` // NT$ at the close, before fees
	Rank         int      `json:"rank"`
	Backup       bool     `json:"backup"` // beyond the free slots: an alternative
}

type HoldingRecommendation struct {
	HoldingID       string   `json:"holdingId"`
	Code            string   `json:"code"`
	Name            string   `json:"name"`
	StrategyID      string   `json:"strategyId"`
	StrategyName    string   `json:"strategyName"`
	Action          string   `json:"action"` // sell or hold
	Reason          string   `json:"reason"`
	Close           float64  `json:"close"`
	EntryDate       string   `json:"entryDate"`
	EntryPrice      float64  `json:"entryPrice"`
	Shares          int64    `json:"shares"`
	Return          float64  `json:"return"` // dividend-adjusted, before costs
	HeldDays        int      `json:"heldDays"`
	MaxHoldDays     int      `json:"maxHoldDays"`
	StopPrice       *float64 `json:"stopPrice"`
	TakeProfitPrice *float64 `json:"takeProfitPrice"`
}

type PlanSummary struct {
	StrategyID   string  `json:"strategyId"`
	StrategyName string  `json:"strategyName"`
	Budget       float64 `json:"budget"`
	PerPosition  float64 `json:"perPosition"`
	MaxPositions int     `json:"maxPositions"`
	Held         int     `json:"held"`
	Matches      int     `json:"matches"` // stocks meeting the entry rule today
	Note         string  `json:"note"`
}

type Recommendations struct {
	Date     string                  `json:"date"` // the close the signals come from
	Plans    []PlanSummary           `json:"plans"`
	Buys     []BuyRecommendation     `json:"buys"`
	Holdings []HoldingRecommendation `json:"holdings"`
}

type HistoryStatus struct {
	Syncing     bool   `json:"syncing"`
	Done        int    `json:"done"`  // dates fetched in the current pass
	Total       int    `json:"total"` // dates the current pass has to fetch
	TradingDays int    `json:"tradingDays"`
	Stocks      int    `json:"stocks"`
	FirstDate   string `json:"firstDate"`
	LastDate    string `json:"lastDate"`
	LastError   string `json:"lastError"`
	LastSyncAt  string `json:"lastSyncAt"` // RFC 3339, empty before the first pass
}

type ResponseRecommendations struct {
	Settings        Settings        `json:"settings"`
	History         HistoryStatus   `json:"history"`
	Recommendations Recommendations `json:"recommendations"`
}

type ResponseHoldings struct {
	Holdings []Holding `json:"holdings"`
}

// SignalPoint is one day of the detail chart: the close and its moving
// averages, on the dividend-adjusted series scaled to today's raw price.
type SignalPoint struct {
	Date  string   `json:"date"`
	Close float64  `json:"close"`
	MA20  *float64 `json:"ma20"`
	MA60  *float64 `json:"ma60"`
}

// SignalLevel is a horizontal price line on the detail chart.
type SignalLevel struct {
	Kind  string  `json:"kind"` // entry, stop or target
	Label string  `json:"label"`
	Price float64 `json:"price"`
}

// SignalOrder is the suggested order when the strategy is applied as a plan.
type SignalOrder struct {
	PerPosition float64 `json:"perPosition"`
	Shares      int64   `json:"shares"`
	Amount      float64 `json:"amount"`
	OddLot      bool    `json:"oddLot"`
}

// SignalPast is how the strategy traded this one stock over the stored history.
type SignalPast struct {
	StartDate string     `json:"startDate"`
	Trades    []SimTrade `json:"trades"` // newest first, an open trade included
	Closed    int        `json:"closed"`
	Wins      int        `json:"wins"`
	AvgReturn float64    `json:"avgReturn"` // of the closed trades
	AvgHold   float64    `json:"avgHold"`   // trading days, closed trades
}

// SignalDetail explains one stock under one strategy at the last close.
type SignalDetail struct {
	Date         string  `json:"date"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Market       string  `json:"market"`
	Close        float64 `json:"close"`
	StrategyID   string  `json:"strategyId"`
	StrategyName string  `json:"strategyName"`
	// buy, backup, hold, sell or none (not a signal today)
	Status      string                 `json:"status"`
	Reason      string                 `json:"reason"`
	Metrics     []Metric               `json:"metrics"`
	Rank        int                    `json:"rank"`       // among today's matches, 0 when not one
	Matches     int                    `json:"matches"`    // how many stocks match today
	IdleReason  string                 `json:"idleReason"` // why the strategy buys nothing today
	PlanApplied bool                   `json:"planApplied"`
	Params      map[string]float64     `json:"params"`
	Rules       []string               `json:"rules"`
	ExitPlan    []string               `json:"exitPlan"`
	Levels      []SignalLevel          `json:"levels"`
	Order       *SignalOrder           `json:"order"`
	Holding     *HoldingRecommendation `json:"holding"`
	Chart       []SignalPoint          `json:"chart"`
	Past        *SignalPast            `json:"past"`
}
