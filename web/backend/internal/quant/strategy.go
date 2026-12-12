package quant

import (
	"fmt"
	"math"
	"sort"

	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

// The types the API returns live in model; these aliases keep the engine readable.
type (
	Param  = model.StrategyParam
	Source = model.StrategySource
	Metric = model.Metric
)

type Params map[string]float64

// Candidate is a stock a strategy wants to buy at the close of a day.
type Candidate struct {
	Stock   int
	Score   float64 // higher is better
	Reason  string
	Metrics []Metric
}

// Position is a holding the engine or the user carries.
type Position struct {
	Stock      int
	EntryDay   int     // first day held (the buy fills at this day's open)
	EntryPrice float64 // raw price paid
	Shares     float64
}

// evaluator is a strategy prepared for one panel and one set of params.
type evaluator interface {
	// candidates to buy at the close of day t, best first
	candidates(t int) []Candidate
	// exit reports whether the strategy's own rule says sell at the close of day t
	exit(pos *Position, t int) (string, bool)
}

// idler is implemented by an evaluator that can stand aside for the whole
// market on a day, so the daily list can say why it has no picks.
type idler interface {
	// idleReason is non-empty when no stock can be bought at the close of day t
	idleReason(t int) string
}

type Strategy struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Category string   `json:"category"`
	Summary  string   `json:"summary"`
	Fits     string   `json:"fits"`  // what market it suits
	Risks    string   `json:"risks"` // how it tends to fail
	Sources  []Source `json:"sources"`
	Params   []Param  `json:"params"`
	// days of history the indicators need before the first signal
	warmup func(p Params) int

	rules   func(p Params) []string
	prepare func(pn *Panel, p Params) evaluator
}

// Rules describes the strategy in plain words for the given params.
func (s *Strategy) Rules(p Params) []string { return s.rules(s.WithDefaults(p)) }

// Warmup is how many trading days of history the strategy needs before its first signal.
func (s *Strategy) Warmup(p Params) int { return s.warmup(s.WithDefaults(p)) + 20 }

// Info describes the strategy for the API, with its rules at the default params.
func (s *Strategy) Info() model.StrategyInfo {
	return model.StrategyInfo{
		ID: s.ID, Name: s.Name, Category: s.Category, Summary: s.Summary, Fits: s.Fits, Risks: s.Risks,
		Sources: s.Sources, Params: s.Params, Rules: s.Rules(nil),
	}
}

// WithDefaults fills in missing params and clamps the rest to their range.
func (s *Strategy) WithDefaults(p Params) Params {
	out := Params{}
	for _, def := range s.Params {
		v, ok := p[def.Key]
		if !ok || math.IsNaN(v) {
			v = def.Default
		}
		out[def.Key] = math.Min(math.Max(v, def.Min), def.Max)
	}
	return out
}

// Common params every strategy carries: how long to hold and when to give up.
func holdingParams(holdDays, stopLoss, takeProfit float64) []Param {
	return []Param{
		{Key: "holdDays", Label: "最長持有天數", Unit: "交易日", Help: "到期就賣出，不論漲跌", Min: 1, Max: 250, Step: 1, Default: holdDays},
		{Key: "stopLoss", Label: "停損", Unit: "%", Help: "從買進價下跌超過這個幅度就賣出，0 表示不設", Min: 0, Max: 50, Step: 1, Default: stopLoss},
		{Key: "takeProfit", Label: "停利", Unit: "%", Help: "從買進價上漲超過這個幅度就賣出，0 表示不設", Min: 0, Max: 200, Step: 1, Default: takeProfit},
		{Key: "minTurnover", Label: "最低日均成交額", Unit: "百萬元", Help: "近 20 日平均成交金額低於此值的股票不考慮，避免買不到或賣不掉", Min: 5, Max: 2000, Step: 5, Default: 50},
	}
}

func holdingRules(p Params) []string {
	out := []string{fmt.Sprintf("最多持有 %.0f 個交易日。", p["holdDays"])}
	if p["stopLoss"] > 0 {
		out = append(out, fmt.Sprintf("收盤比買進價跌超過 %.0f%% 時停損。", p["stopLoss"]))
	}
	if p["takeProfit"] > 0 {
		out = append(out, fmt.Sprintf("收盤比買進價漲超過 %.0f%% 時停利。", p["takeProfit"]))
	}
	out = append(out, fmt.Sprintf("只考慮近 20 日平均成交金額超過 %.0f 百萬元、股價 10 元以上的普通股。", p["minTurnover"]))
	return out
}

// eligible is the shared universe filter: liquid common stocks that traded today.
func eligible(s *Series, t int, p Params) bool {
	if !s.IsCommonStock() || !s.traded(t) || s.Close[t] < 10 {
		return false
	}
	turnover := avgOver(s.Turnover, t, 20)
	return !math.IsNaN(turnover) && turnover >= p["minTurnover"]*1e6
}

var registry = []*Strategy{}

func register(s *Strategy) { registry = append(registry, s) }

// Strategies lists the library in display order.
func Strategies() []*Strategy { return registry }

func StrategyByID(id string) (*Strategy, bool) {
	for _, s := range registry {
		if s.ID == id {
			return s, true
		}
	}
	return nil, false
}

func sortCandidates(c []Candidate) []Candidate {
	sort.SliceStable(c, func(i, j int) bool { return c[i].Score > c[j].Score })
	return c
}

func pct(v float64) string { return fmt.Sprintf("%+.1f%%", v*100) }
func price(v float64) string {
	if v >= 100 {
		return fmt.Sprintf("%.1f", v)
	}
	return fmt.Sprintf("%.2f", v)
}
