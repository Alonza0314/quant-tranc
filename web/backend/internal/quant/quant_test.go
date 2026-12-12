package quant

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

func fp(v float64) *float64 { return &v }

// bar is one stock on one synthetic day; open defaults to close.
type bar struct {
	close, open, ref, volume float64
}

// makeDays builds n trading days where stocks[code](t) gives each bar.
func makeDays(n int, stocks map[string]func(t int) bar) []*model.MarketDay {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	days := make([]*model.MarketDay, n)
	for t := range n {
		day := &model.MarketDay{Date: start.AddDate(0, 0, t).Format("2006-01-02"), Trading: true, Taiex: fp(20000)}
		for code, gen := range stocks {
			b := gen(t)
			if b.open == 0 {
				b.open = b.close
			}
			if b.volume == 0 {
				b.volume = 1000
			}
			row := model.DayRow{Code: code, Name: code, Market: "tse", Open: fp(b.open), High: fp(math.Max(b.open, b.close)),
				Low: fp(math.Min(b.open, b.close)), Close: b.close, Volume: b.volume, Turnover: 1e9}
			if b.ref > 0 {
				row.Ref = fp(b.ref)
			}
			day.Rows = append(day.Rows, row)
		}
		days[t] = day
	}
	return days
}

func flat(v float64) func(int) bar { return func(int) bar { return bar{close: v} } }

func TestAdjustedPriceIgnoresDividend(t *testing.T) {
	pn := BuildPanel(makeDays(5, map[string]func(int) bar{
		"2330": func(t int) bar {
			if t >= 3 {
				return bar{close: 95, ref: 95} // ex-dividend of 5 on day 3
			}
			return bar{close: 100}
		},
	}))
	s, _ := pn.Stock("2330")
	if math.Abs(s.Adj[4]-100) > 1e-9 {
		t.Fatalf("a dividend should not look like a loss: adjusted %v", s.Adj)
	}
	if math.Abs(s.Factor[4]-100.0/95) > 1e-9 || s.Factor[0] != 1 {
		t.Fatalf("unexpected factors %v", s.Factor)
	}
}

func TestCorporateActionWithoutReference(t *testing.T) {
	pn := BuildPanel(makeDays(4, map[string]func(int) bar{
		"1435": func(t int) bar {
			switch t {
			case 2:
				return bar{close: 50} // resumed after a capital reduction, no reference price
			case 3:
				return bar{close: 52}
			}
			return bar{close: 35}
		},
	}))
	s, _ := pn.Stock("1435")
	if s.Adj[2] != 35 || math.Abs(s.Adj[3]-35*52.0/50) > 1e-9 {
		t.Fatalf("a jump beyond the daily limit should not count as a gain: %v", s.Adj)
	}
}

// breakoutStock is flat at 50, breaks out on day 300 with triple volume,
// then falls through the stop on day 310.
func breakoutStock(t int) bar {
	switch {
	case t < 300:
		return bar{close: 50 + 0.01*float64(t%3)}
	case t == 300:
		return bar{close: 55, volume: 3000}
	case t < 310:
		return bar{close: 56}
	default:
		return bar{close: 51} // -8.9%, within the daily limit
	}
}

func TestSimulateBreakoutAndStopLoss(t *testing.T) {
	pn := BuildPanel(makeDays(320, map[string]func(int) bar{"1101": breakoutStock, "0050": flat(100)}))
	params := Params{"entryDays": 20, "exitDays": 10, "volRatio": 1.5, "stopLoss": 8, "holdDays": 120}
	res, err := Simulate(pn, breakout, params, SimConfig{Capital: 1e6, MaxPositions: 2, Days: 100})
	if err != nil {
		t.Fatal(err)
	}
	if res.Equity[0].Value != 1e6 {
		t.Fatalf("equity should start at the capital, got %v", res.Equity[0].Value)
	}
	if len(res.Trades) != 1 {
		t.Fatalf("want one trade, got %+v", res.Trades)
	}
	tr := res.Trades[0]
	if tr.EntryDate != pn.Dates[301] || tr.EntryPrice != 56 {
		t.Errorf("the signal on day 300 should fill at day 301's open: %+v", tr)
	}
	if tr.ExitDate != pn.Dates[311] || !strings.Contains(tr.ExitReason, "停損") {
		t.Errorf("the stop on day 310 should sell at day 311's open: %+v", tr)
	}
	// half the capital buys 8 lots at 56; costs make it a bit worse than 51/56 - 1
	if tr.Shares != 8000 || tr.ExitPrice != 51 || tr.Return > 51.0/56-1 || tr.Return < -0.11 {
		t.Errorf("unexpected size or return: %+v", tr)
	}
	if res.Metrics.Costs <= 0 || res.Metrics.Trades != 1 || res.Metrics.WinRate != 0 {
		t.Errorf("unexpected metrics %+v", res.Metrics)
	}
	if math.Abs(res.Metrics.BenchmarkReturn-(-FeeRate)) > 1e-9 {
		t.Errorf("flat 0050 should only lose the fee, got %v", res.Metrics.BenchmarkReturn)
	}
}

func TestRecommendBuysAndJudgesHoldings(t *testing.T) {
	pn := BuildPanel(makeDays(301, map[string]func(int) bar{"1101": breakoutStock, "2002": flat(30), "0050": flat(100)}))
	plans := []PlanInput{{Strategy: breakout, Params: Params{"entryDays": 20, "volRatio": 1.5, "stopLoss": 8}, AllocationPct: 50, MaxPositions: 5}}
	holdings := []HoldingInput{
		{ID: "h1", Code: "2002", StrategyID: "breakout", EntryDate: pn.Dates[250], EntryPrice: 34, Shares: 1000},
		{ID: "h2", Code: "2002", StrategyID: "rsi-pullback", EntryDate: pn.Dates[299], EntryPrice: 30, Shares: 100},
	}
	rec := Recommend(pn, plans, holdings, 1e6, false)

	if rec.Date != pn.Dates[300] || len(rec.Buys) != 1 {
		t.Fatalf("want one buy at the last close, got %+v", rec)
	}
	b := rec.Buys[0]
	if b.Code != "1101" || b.Backup || b.Shares != 1000 || !strings.Contains(b.Reason, "新高") {
		t.Errorf("unexpected buy %+v", b) // 100,000 per position buys one lot at 55
	}
	if rec.Plans[0].Held != 1 || rec.Plans[0].Matches != 1 {
		t.Errorf("unexpected plan summary %+v", rec.Plans[0])
	}
	if h := rec.Holdings[0]; h.Action != "sell" || !strings.Contains(h.Reason, "停損") {
		t.Errorf("bought at 34, now 30: below the 8%% stop, got %+v", h)
	}
	if h := rec.Holdings[1]; h.StrategyName != rsiPullback.Name || h.HeldDays != 2 {
		t.Errorf("a holding of a removed plan uses its strategy's defaults: %+v", h)
	}
}

func TestSharesFor(t *testing.T) {
	if got := SharesFor(100000, 55, false); got != 1000 {
		t.Errorf("board lots: got %d", got)
	}
	if got := SharesFor(100000, 55, true); got != 1815 {
		t.Errorf("odd lots: got %d", got)
	}
	if got := SharesFor(50000, 1085, false); got != 0 {
		t.Errorf("a lot of 2330 costs more than the budget: got %d", got)
	}
}

func TestEveryStrategyRunsAndDescribesItself(t *testing.T) {
	pn := BuildPanel(makeDays(320, map[string]func(int) bar{"1101": breakoutStock, "0050": flat(100)}))
	for _, st := range Strategies() {
		if len(st.Rules(nil)) == 0 || len(st.Sources) == 0 || st.Summary == "" {
			t.Errorf("%s is missing its description", st.ID)
		}
		if _, err := Simulate(pn, st, nil, SimConfig{Capital: 1e6, MaxPositions: 5, Days: 60}); err != nil {
			t.Errorf("%s: %v", st.ID, err)
		}
	}
}

func TestRecommendExplainsMarketFilter(t *testing.T) {
	days := makeDays(120, map[string]func(int) bar{"1101": breakoutStock, "0050": flat(100)})
	days[len(days)-1].Taiex = fp(15000) // the index falls under its 60-day average
	pn := BuildPanel(days)
	plans := []PlanInput{{Strategy: volAdjMomentum, Params: volAdjMomentum.WithDefaults(nil), AllocationPct: 100, MaxPositions: 3}}
	rec := Recommend(pn, plans, nil, 1e6, true)
	if len(rec.Buys) != 0 || !strings.Contains(rec.Plans[0].Note, "大盤濾網") {
		t.Errorf("the market filter should block buys and say so: %+v", rec.Plans[0])
	}
}

func TestExplainSignalAndPast(t *testing.T) {
	pn := BuildPanel(makeDays(301, map[string]func(int) bar{"1101": breakoutStock, "2002": flat(30), "0050": flat(100)}))
	p := Params{"entryDays": 20, "volRatio": 1.5, "stopLoss": 8}

	d, err := Explain(pn, breakout, p, "1101", 0)
	if err != nil {
		t.Fatal(err)
	}
	if d.Status != "match" || d.Rank != 1 || !strings.Contains(d.Reason, "新高") {
		t.Errorf("1101 breaks out at the last close: %+v", d)
	}
	if len(d.Chart) != chartDays || d.Chart[len(d.Chart)-1].Close != d.Close || d.Chart[len(d.Chart)-1].MA60 == nil {
		t.Errorf("the chart should end at today's close with its averages: %+v", d.Chart[len(d.Chart)-1])
	}
	if len(d.Levels) != 1 || d.Levels[0].Kind != "stop" || math.Abs(d.Levels[0].Price-d.Close*0.92) > 1e-9 {
		t.Errorf("an 8%% stop under today's close: %+v", d.Levels)
	}
	if d.Past == nil {
		t.Fatal("the past trades are missing")
	}
	for _, tr := range d.Past.Trades {
		if tr.Code != "1101" {
			t.Errorf("the past only trades the stock asked about: %+v", tr)
		}
	}

	held, err := Explain(pn, breakout, p, "2002", 34)
	if err != nil {
		t.Fatal(err)
	}
	if held.Status != "none" || held.Levels[0].Kind != "entry" || held.Levels[1].Price != 34*0.92 {
		t.Errorf("a flat stock is no signal; its stop is measured from the entry: %+v", held)
	}
	if _, err := Explain(pn, breakout, p, "9999", 0); !errors.Is(err, ErrUnknownStock) {
		t.Errorf("an unknown code: got %v", err)
	}
}
