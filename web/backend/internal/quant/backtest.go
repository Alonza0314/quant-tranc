package quant

import (
	"errors"
	"math"

	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

type SimConfig struct {
	Capital      float64
	MaxPositions int
	OddLot       bool
	// trading days of history to simulate, counted back from the last day
	Days int
	// Only, when set, restricts the buys to this one stock code
	Only string
	// ev reuses an evaluator already prepared for the same params
	ev evaluator
}

type (
	Point     = model.EquityPoint
	Trade     = model.SimTrade
	Metrics   = model.SimMetrics
	SimResult = model.SimResult
)

const BenchmarkCode = "0050"

var (
	ErrNotEnoughHistory = errors.New("not enough history for this strategy")
	ErrUnknownStock     = errors.New("the stock is not in the history")
)

type held struct {
	Position
	cost        float64 // money paid including the fee
	entryReason string
	exitReason  string // set once an exit is decided, filled at the next open
}

// Simulate runs st over the last cfg.Days trading days of pn: signals at each
// close, orders filled at the next open, costs and dividends included.
func Simulate(pn *Panel, st *Strategy, params Params, cfg SimConfig) (*SimResult, error) {
	p := st.WithDefaults(params)
	last := pn.Last()
	start := last - cfg.Days + 1
	if w := st.Warmup(p); start < w {
		start = w
	}
	if cfg.MaxPositions < 1 {
		cfg.MaxPositions = 1
	}
	if last-start < 20 {
		return nil, ErrNotEnoughHistory
	}

	only := -1
	if cfg.Only != "" {
		i, ok := pn.byCode[cfg.Only]
		if !ok {
			return nil, ErrUnknownStock
		}
		only = i
	}

	ev := cfg.ev
	if ev == nil {
		ev = st.prepare(pn, p)
	}
	cash := cfg.Capital
	positions := []*held{}
	pending := []Candidate{}
	trades := []Trade{}
	equity := make([]Point, 0, last-start+1)
	costs, investedSum := 0.0, 0.0
	prevEquity := cfg.Capital

	closeTrade := func(h *held, t int, px float64) {
		s := pn.Stocks[h.Stock]
		value := h.Shares * px * s.Factor[t] / s.Factor[h.EntryDay]
		f := fee(value, cfg.OddLot)
		tax := math.Round(value * TaxRate)
		cash += value - f - tax
		costs += f + tax
		trades = append(trades, Trade{
			Code: s.Code, Name: s.Name,
			EntryDate: pn.Dates[h.EntryDay], EntryPrice: h.EntryPrice,
			ExitDate: pn.Dates[t], ExitPrice: px, Shares: h.Shares,
			Return:   (value-f-tax)/h.cost - 1,
			HoldDays: t - h.EntryDay, EntryReason: h.entryReason, ExitReason: h.exitReason,
		})
	}

	for t := start; t <= last; t++ {
		// 1. fill yesterday's decisions at today's open: sells first, to free cash
		kept := positions[:0]
		for _, h := range positions {
			s := pn.Stocks[h.Stock]
			if h.exitReason != "" && !math.IsNaN(s.Open[t]) {
				closeTrade(h, t, s.Open[t])
				continue
			}
			kept = append(kept, h)
		}
		positions = kept
		budget := prevEquity / float64(cfg.MaxPositions)
		for _, c := range pending {
			s := pn.Stocks[c.Stock]
			px := s.Open[t]
			if math.IsNaN(px) || len(positions) >= cfg.MaxPositions {
				continue
			}
			shares := sharesFor(math.Min(budget, cash), px, cfg.OddLot)
			if shares == 0 {
				continue
			}
			value := shares * px
			f := fee(value, cfg.OddLot)
			cash -= value + f
			costs += f
			positions = append(positions, &held{
				Position:    Position{Stock: c.Stock, EntryDay: t, EntryPrice: px, Shares: shares},
				cost:        value + f,
				entryReason: c.Reason,
			})
		}
		pending = pending[:0]

		// 2. value the book at the close
		invested := 0.0
		for _, h := range positions {
			s := pn.Stocks[h.Stock]
			invested += h.Shares * s.Adj[t] / s.Factor[h.EntryDay]
		}
		total := cash + invested
		equity = append(equity, Point{Date: pn.Dates[t], Value: total})
		if total > 0 {
			investedSum += invested / total
		}
		prevEquity = total
		if t == last {
			break
		}

		// 3. decide exits and entries for tomorrow's open
		inBook := map[int]bool{}
		open := 0
		for _, h := range positions {
			inBook[h.Stock] = true
			if h.exitReason == "" {
				if reason, ok := checkExit(ev, p, pn.Stocks[h.Stock], &h.Position, t); ok {
					h.exitReason = reason
				}
			}
			if h.exitReason == "" {
				open++
			}
		}
		for _, c := range ev.candidates(t) {
			if open+len(pending) >= cfg.MaxPositions {
				break
			}
			if only >= 0 && c.Stock != only {
				continue
			}
			if !inBook[c.Stock] {
				pending = append(pending, c)
			}
		}
	}

	// positions still held at the end are listed as open trades
	for _, h := range positions {
		s := pn.Stocks[h.Stock]
		trades = append(trades, Trade{
			Code: s.Code, Name: s.Name,
			EntryDate: pn.Dates[h.EntryDay], EntryPrice: h.EntryPrice, ExitPrice: s.Close[last],
			Shares: h.Shares, Return: h.Shares*s.Adj[last]/s.Factor[h.EntryDay]/h.cost - 1,
			HoldDays: last - h.EntryDay, EntryReason: h.entryReason,
		})
	}
	for i, j := 0, len(trades)-1; i < j; i, j = i+1, j-1 {
		trades[i], trades[j] = trades[j], trades[i]
	}

	res := &SimResult{
		StartDate: pn.Dates[start], EndDate: pn.Dates[last],
		Equity: equity, Benchmark: benchmark(pn, start, cfg.Capital), Trades: trades,
	}
	res.Metrics = summarize(equity, trades, cfg.Capital)
	res.Metrics.Costs = costs
	res.Metrics.Exposure = investedSum / float64(len(equity))
	if len(res.Benchmark) > 0 {
		b := summarize(res.Benchmark, nil, cfg.Capital)
		res.Metrics.BenchmarkReturn, res.Metrics.BenchmarkCAGR, res.Metrics.BenchmarkMaxDrawdown = b.TotalReturn, b.CAGR, b.MaxDrawdown
	}
	return res, nil
}

// benchmark is buy-and-hold 0050 from the start, dividends reinvested.
func benchmark(pn *Panel, start int, capital float64) []Point {
	s, ok := pn.Stock(BenchmarkCode)
	if !ok || math.IsNaN(s.Adj[start]) {
		return []Point{}
	}
	base := s.Adj[start]
	out := make([]Point, 0, len(pn.Dates)-start)
	for t := start; t < len(pn.Dates); t++ {
		out = append(out, Point{Date: pn.Dates[t], Value: capital * (1 - FeeRate) * s.Adj[t] / base})
	}
	return out
}

// summarize measures equity against the capital it started from.
func summarize(equity []Point, trades []Trade, capital float64) Metrics {
	m := Metrics{}
	if len(equity) < 2 {
		return m
	}
	lastV := equity[len(equity)-1].Value
	m.TotalReturn = lastV/capital - 1
	years := float64(len(equity)-1) / 252
	if years > 0 && lastV > 0 {
		m.CAGR = math.Pow(lastV/capital, 1/years) - 1
	}
	peak, sum, sq := capital, 0.0, 0.0
	for i, pt := range equity {
		peak = math.Max(peak, pt.Value)
		m.MaxDrawdown = math.Min(m.MaxDrawdown, pt.Value/peak-1)
		if i > 0 {
			r := pt.Value/equity[i-1].Value - 1
			sum += r
			sq += r * r
		}
	}
	n := float64(len(equity) - 1)
	mean := sum / n
	if sd := math.Sqrt(math.Max(sq/n-mean*mean, 0)); sd > 0 {
		m.Sharpe = mean / sd * math.Sqrt(252)
	}
	closed, wins, days := 0, 0, 0
	for _, tr := range trades {
		if tr.ExitDate == "" {
			continue
		}
		closed++
		days += tr.HoldDays
		if tr.Return > 0 {
			wins++
		}
	}
	m.Trades = closed
	if closed > 0 {
		m.WinRate = float64(wins) / float64(closed)
		m.AvgHoldDays = float64(days) / float64(closed)
	}
	return m
}
