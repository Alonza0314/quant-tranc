package quant

import (
	"fmt"
	"math"
)

// positionReturn is the dividend-adjusted return of pos at the close of day t.
func positionReturn(s *Series, pos *Position, t int) float64 {
	entryFactor := s.Factor[pos.EntryDay]
	if math.IsNaN(entryFactor) || pos.EntryPrice <= 0 {
		return nan
	}
	return s.Adj[t]/(pos.EntryPrice*entryFactor) - 1
}

// checkExit applies the shared holding rules, then the strategy's own exit,
// to pos at the close of day t.
func checkExit(ev evaluator, p Params, s *Series, pos *Position, t int) (string, bool) {
	ret := positionReturn(s, pos, t)
	held := t - pos.EntryDay + 1
	switch {
	case p["stopLoss"] > 0 && ret <= -p["stopLoss"]/100:
		return fmt.Sprintf("停損：已下跌 %s，超過 %.0f%% 停損線。", pct(ret), p["stopLoss"]), true
	case p["takeProfit"] > 0 && ret >= p["takeProfit"]/100:
		return fmt.Sprintf("停利：已上漲 %s，達到 %.0f%% 停利目標。", pct(ret), p["takeProfit"]), true
	}
	if reason, ok := ev.exit(pos, t); ok {
		return reason, true
	}
	if float64(held) >= p["holdDays"] {
		return fmt.Sprintf("已持有 %d 個交易日，達到最長持有天數。", held), true
	}
	return "", false
}
