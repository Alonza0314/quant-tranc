package quant

import (
	"errors"
	"fmt"
	"math"

	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

type (
	SignalDetail = model.SignalDetail
	SignalPoint  = model.SignalPoint
	SignalLevel  = model.SignalLevel
	SignalPast   = model.SignalPast
)

// chartDays is how much price history the detail page draws.
const chartDays = 120

// Explain describes one stock under st at the last close: whether it is a
// signal today and why, the exit plan, a price chart and how the strategy has
// traded this stock over the stored history. entryPrice > 0 means the stock
// is held, bought at that price, and the exit plan is measured from it.
func Explain(pn *Panel, st *Strategy, params Params, code string, entryPrice float64) (*SignalDetail, error) {
	idx, ok := pn.byCode[code]
	if !ok {
		return nil, ErrUnknownStock
	}
	p := st.WithDefaults(params)
	t := pn.Last()
	s := pn.Stocks[idx]
	ev := st.prepare(pn, p)

	d := &SignalDetail{
		Date: pn.Dates[t], Code: s.Code, Name: s.Name, Market: s.Market, Close: s.Close[t],
		StrategyID: st.ID, StrategyName: st.Name, Status: "none",
		Params: p, Rules: st.Rules(p), Metrics: []Metric{}, Levels: []SignalLevel{}, Chart: []SignalPoint{},
	}

	candidates := ev.candidates(t)
	d.Matches = len(candidates)
	for k, c := range candidates {
		if c.Stock == idx {
			d.Status, d.Rank, d.Reason, d.Metrics = "match", k+1, c.Reason, c.Metrics
			break
		}
	}
	if id, ok := ev.(idler); ok {
		d.IdleReason = id.idleReason(t)
	}
	if d.Rank == 0 {
		switch {
		case d.IdleReason != "":
			d.Reason = d.IdleReason
		case !eligible(s, t, p):
			d.Reason = "這檔股票今天不在策略的選股範圍：只看普通股、股價 10 元以上、近 20 日平均成交金額夠大，且今天有成交。"
		default:
			d.Reason = "今天沒有符合這個策略的進場條件。"
		}
	}

	d.ExitPlan, d.Levels = exitPlan(p, s.Close[t], entryPrice)
	d.Chart = priceChart(pn, s, t)

	past, err := Simulate(pn, st, p, SimConfig{Capital: 1e6, MaxPositions: 1, OddLot: true, Days: len(pn.Dates), Only: code, ev: ev})
	switch {
	case errors.Is(err, ErrNotEnoughHistory):
	case err != nil:
		return nil, err
	default:
		d.Past = summarizePast(past)
	}
	return d, nil
}

// exitPlan turns the shared holding params into prices, measured from what
// was paid when held, else from today's close as an estimate of tomorrow's fill.
func exitPlan(p Params, close, entryPrice float64) ([]string, []SignalLevel) {
	ref, basis := close, "以今天收盤價估算，實際以成交價為準"
	levels := []SignalLevel{}
	if entryPrice > 0 {
		ref, basis = entryPrice, "以你的買進價計算"
		levels = append(levels, SignalLevel{Kind: "entry", Label: "買進價", Price: entryPrice})
	}
	plan := []string{}
	if p["stopLoss"] > 0 {
		v := ref * (1 - p["stopLoss"]/100)
		plan = append(plan, fmt.Sprintf("停損：收盤跌到 %s 以下（跌 %.0f%%）就賣，%s。", priceText(v), p["stopLoss"], basis))
		levels = append(levels, SignalLevel{Kind: "stop", Label: "停損", Price: v})
	} else {
		plan = append(plan, "這組參數沒有設定停損，只靠策略本身的出場條件和持有天數出場。")
	}
	if p["takeProfit"] > 0 {
		v := ref * (1 + p["takeProfit"]/100)
		plan = append(plan, fmt.Sprintf("停利：收盤漲到 %s 以上（漲 %.0f%%）就賣。", priceText(v), p["takeProfit"]))
		levels = append(levels, SignalLevel{Kind: "target", Label: "停利", Price: v})
	}
	plan = append(plan, fmt.Sprintf("最多持有 %.0f 個交易日，時間到就賣，避免資金卡住。", p["holdDays"]))
	plan = append(plan, "策略本身的出場條件見上方規則；每天收盤後會自動檢查，觸發時出現在「今日推薦」的要賣出。")
	return plan, levels
}

func priceText(v float64) string {
	if v >= 100 {
		return fmt.Sprintf("%.1f", v)
	}
	return fmt.Sprintf("%.2f", v)
}

// priceChart draws the last chartDays closes with their 20 and 60 day averages.
// It uses the adjusted series so a dividend is not a fall, scaled so the last
// point equals today's raw price.
func priceChart(pn *Panel, s *Series, t int) []SignalPoint {
	scale := nan
	for k := t; k >= 0; k-- {
		if !math.IsNaN(s.Adj[k]) && s.Adj[k] > 0 && !math.IsNaN(s.Close[k]) {
			scale = s.Close[k] / s.Adj[k]
			break
		}
	}
	if math.IsNaN(scale) {
		return []SignalPoint{}
	}
	ma20, ma60 := sma(s.Adj, 20), sma(s.Adj, 60)
	opt := func(v float64) *float64 {
		if math.IsNaN(v) {
			return nil
		}
		v *= scale
		return &v
	}
	out := make([]SignalPoint, 0, chartDays)
	for k := max(t-chartDays+1, 0); k <= t; k++ {
		if math.IsNaN(s.Adj[k]) || !s.traded(k) {
			continue
		}
		out = append(out, SignalPoint{Date: pn.Dates[k], Close: s.Adj[k] * scale, MA20: opt(ma20[k]), MA60: opt(ma60[k])})
	}
	return out
}

func summarizePast(r *SimResult) *SignalPast {
	past := &SignalPast{StartDate: r.StartDate, Trades: r.Trades}
	sumRet, sumHold := 0.0, 0
	for _, tr := range r.Trades {
		if tr.ExitDate == "" {
			continue
		}
		past.Closed++
		sumRet += tr.Return
		sumHold += tr.HoldDays
		if tr.Return > 0 {
			past.Wins++
		}
	}
	if past.Closed > 0 {
		past.AvgReturn = sumRet / float64(past.Closed)
		past.AvgHold = float64(sumHold) / float64(past.Closed)
	}
	return past
}
