// Package quant turns the stored market history into aligned series and runs
// the strategies on them, for both simulations and the daily recommendations.
package quant

import (
	"math"
	"regexp"

	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

var nan = math.NaN()

// dailyLimit is the most a Taiwan stock can move in a day (10%), with room
// for tick rounding.
const dailyLimit = 0.105

// Series is one stock over the panel's dates. High and low are not kept:
// no strategy uses them and the panel holds the whole market. Prices are raw (what the
// exchange printed); Factor turns them into dividend- and split-adjusted
// prices: adjusted = raw * Factor. Days without a trade hold NaN.
type Series struct {
	Code   string
	Name   string
	Market string

	Open, Close   []float64
	Factor        []float64
	Volume        []float64 // board lots (張)
	Turnover      []float64 // NT$
	PE, Yield, PB []float64

	// adjusted close carried forward over days without a trade, for indicators
	Adj []float64
}

// Panel is every stock aligned on the same trading dates, oldest first.
type Panel struct {
	Dates  []string
	Taiex  []float64
	Stocks []*Series
	byCode map[string]int
}

func (p *Panel) Last() int { return len(p.Dates) - 1 }

func (p *Panel) Stock(code string) (*Series, bool) {
	if p == nil {
		return nil, false
	}
	i, ok := p.byCode[code]
	if !ok {
		return nil, false
	}
	return p.Stocks[i], true
}

// DayIndex returns the first trading day on or after date, or -1.
func (p *Panel) DayIndex(date string) int {
	for i, d := range p.Dates {
		if d >= date {
			return i
		}
	}
	return -1
}

var commonStock = regexp.MustCompile(`^[1-9][0-9]{3}$`)

// IsCommonStock is false for ETFs (00xx) and other funds.
func (s *Series) IsCommonStock() bool { return commonStock.MatchString(s.Code) }

func nanSlice(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = nan
	}
	return out
}

func val(p *float64) float64 {
	if p == nil {
		return nan
	}
	return *p
}

// BuildPanel aligns the trading days (oldest first) into per-stock series.
func BuildPanel(days []*model.MarketDay) *Panel {
	n := len(days)
	p := &Panel{Dates: make([]string, n), Taiex: nanSlice(n), byCode: map[string]int{}}
	refs := map[int][]float64{}

	for t, day := range days {
		p.Dates[t] = day.Date
		p.Taiex[t] = val(day.Taiex)
		for _, r := range day.Rows {
			idx, ok := p.byCode[r.Code]
			if !ok {
				idx = len(p.Stocks)
				p.byCode[r.Code] = idx
				p.Stocks = append(p.Stocks, &Series{
					Code: r.Code, Market: r.Market,
					Open: nanSlice(n), Close: nanSlice(n),
					Factor: nanSlice(n), Volume: nanSlice(n), Turnover: nanSlice(n),
					PE: nanSlice(n), Yield: nanSlice(n), PB: nanSlice(n), Adj: nanSlice(n),
				})
				refs[idx] = nanSlice(n)
			}
			s := p.Stocks[idx]
			s.Name, s.Market = r.Name, r.Market // keep the latest name
			s.Open[t], s.Close[t] = val(r.Open), r.Close
			s.Volume[t], s.Turnover[t] = r.Volume, r.Turnover
			s.PE[t], s.Yield[t], s.PB[t] = val(r.PE), val(r.Yield), val(r.PB)
			refs[idx][t] = val(r.Ref)
		}
	}

	for idx, s := range p.Stocks {
		buildAdjusted(s, refs[idx])
	}
	return p
}

// buildAdjusted chains each day's true return (close / reference price) so
// that ex-dividend drops and splits do not look like losses.
func buildAdjusted(s *Series, ref []float64) {
	lastClose, lastAdj := nan, nan
	for t, c := range s.Close {
		if math.IsNaN(c) {
			s.Adj[t] = lastAdj
			continue
		}
		switch {
		case math.IsNaN(lastAdj):
			s.Adj[t] = c
		case !math.IsNaN(ref[t]) && ref[t] > 0:
			s.Adj[t] = lastAdj * c / ref[t]
		case math.Abs(c/lastClose-1) > dailyLimit:
			// beyond the daily price limit with no reference price: a capital
			// reduction or other corporate action, not a return
			s.Adj[t] = lastAdj
		default:
			s.Adj[t] = lastAdj * c / lastClose
		}
		s.Factor[t] = s.Adj[t] / c
		lastClose, lastAdj = c, s.Adj[t]
	}
	// an open without a close is not a usable trade
	for t := range s.Open {
		if math.IsNaN(s.Factor[t]) {
			s.Open[t] = nan
		}
	}
}

func (s *Series) traded(t int) bool { return !math.IsNaN(s.Close[t]) }
