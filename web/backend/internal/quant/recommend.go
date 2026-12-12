package quant

import (
	"fmt"
	"math"

	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

// PlanInput is one applied strategy with its share of the capital.
type PlanInput struct {
	Strategy      *Strategy
	Params        Params
	AllocationPct float64
	MaxPositions  int
}

type HoldingInput struct {
	ID         string
	Code       string
	StrategyID string
	EntryDate  string
	EntryPrice float64
	Shares     int64
}

type (
	BuyRec          = model.BuyRecommendation
	HoldingRec      = model.HoldingRecommendation
	PlanSummary     = model.PlanSummary
	Recommendations = model.Recommendations
)

const backupsPerPlan = 5

// Recommend scans the whole market at the last close: for each plan, the
// stocks to buy at the next open, and for each holding, whether its own
// strategy says sell.
func Recommend(pn *Panel, plans []PlanInput, holdings []HoldingInput, capital float64, oddLot bool) *Recommendations {
	t := pn.Last()
	rec := &Recommendations{Date: pn.Dates[t], Plans: []PlanSummary{}, Buys: []BuyRec{}, Holdings: []HoldingRec{}}

	type prepared struct {
		plan PlanInput
		p    Params
		ev   evaluator
	}
	byID := map[string]*prepared{}
	order := []*prepared{}
	for _, pl := range plans {
		p := pl.Strategy.WithDefaults(pl.Params)
		pr := &prepared{plan: pl, p: p, ev: pl.Strategy.prepare(pn, p)}
		byID[pl.Strategy.ID] = pr
		order = append(order, pr)
	}

	heldCodes := map[string]bool{}
	heldPerPlan := map[string]int{}
	for _, h := range holdings {
		heldCodes[h.Code] = true
		pr := byID[h.StrategyID]
		if pr == nil {
			// the plan was removed: judge the holding by its strategy's defaults
			st, ok := StrategyByID(h.StrategyID)
			if !ok {
				rec.Holdings = append(rec.Holdings, HoldingRec{HoldingID: h.ID, Code: h.Code, StrategyID: h.StrategyID, Action: "hold",
					Reason: "找不到買進時使用的策略，無法判斷出場。", EntryDate: h.EntryDate, EntryPrice: h.EntryPrice, Shares: h.Shares})
				continue
			}
			p := st.WithDefaults(nil)
			pr = &prepared{plan: PlanInput{Strategy: st, Params: p}, p: p, ev: st.prepare(pn, p)}
			byID[h.StrategyID] = pr
		}
		heldPerPlan[h.StrategyID]++
		rec.Holdings = append(rec.Holdings, judgeHolding(pn, pr.plan.Strategy, pr.p, pr.ev, h, t))
	}

	for _, pr := range order {
		pl := pr.plan
		budget := capital * pl.AllocationPct / 100
		maxPos := max(pl.MaxPositions, 1)
		perPos := budget / float64(maxPos)
		summary := PlanSummary{
			StrategyID: pl.Strategy.ID, StrategyName: pl.Strategy.Name,
			Budget: budget, PerPosition: perPos, MaxPositions: maxPos, Held: heldPerPlan[pl.Strategy.ID],
		}
		candidates := pr.ev.candidates(t)
		summary.Matches = len(candidates)
		slots := maxPos - summary.Held
		if slots <= 0 {
			summary.Note = "已持有上限檔數，等持股賣出後才會買新的。"
		}
		if len(candidates) == 0 {
			summary.Note = "今天沒有股票符合這個策略的進場條件。"
			if id, ok := pr.ev.(idler); ok {
				if why := id.idleReason(t); why != "" {
					summary.Note = why
				}
			}
		}

		rank := 0
		for _, c := range candidates {
			s := pn.Stocks[c.Stock]
			if heldCodes[s.Code] {
				continue
			}
			rank++
			backup := rank > max(slots, 0)
			if backup && rank > max(slots, 0)+backupsPerPlan {
				break
			}
			shares := SharesFor(perPos, s.Close[t], oddLot)
			reason := c.Reason
			if shares == 0 {
				reason += fmt.Sprintf(" 一張約 %.0f 元，超過每檔預算 %.0f 元", s.Close[t]*LotShares, perPos)
				if !oddLot {
					reason += "，可在設定開啟零股。"
				} else {
					reason += "。"
				}
			}
			rec.Buys = append(rec.Buys, BuyRec{
				StrategyID: pl.Strategy.ID, StrategyName: pl.Strategy.Name,
				Code: s.Code, Name: s.Name, Market: s.Market, Close: s.Close[t],
				Reason: reason, Metrics: c.Metrics,
				Shares: shares, Amount: float64(shares) * s.Close[t], Rank: rank, Backup: backup,
			})
			if !backup {
				heldCodes[s.Code] = true // one strategy per stock
			}
		}
		rec.Plans = append(rec.Plans, summary)
	}
	return rec
}

func judgeHolding(pn *Panel, st *Strategy, p Params, ev evaluator, h HoldingInput, t int) HoldingRec {
	out := HoldingRec{
		HoldingID: h.ID, Code: h.Code, StrategyID: st.ID, StrategyName: st.Name, Action: "hold",
		EntryDate: h.EntryDate, EntryPrice: h.EntryPrice, Shares: h.Shares, MaxHoldDays: int(p["holdDays"]),
	}
	if p["stopLoss"] > 0 {
		v := h.EntryPrice * (1 - p["stopLoss"]/100)
		out.StopPrice = &v
	}
	if p["takeProfit"] > 0 {
		v := h.EntryPrice * (1 + p["takeProfit"]/100)
		out.TakeProfitPrice = &v
	}

	idx, ok := pn.byCode[h.Code]
	if !ok {
		out.Reason = "歷史資料裡沒有這檔股票，無法判斷。"
		return out
	}
	s := pn.Stocks[idx]
	out.Name, out.Close = s.Name, s.Close[t]
	entry := pn.DayIndex(h.EntryDate)
	if entry < 0 || math.IsNaN(s.Factor[entry]) {
		out.Reason = "今天才買進，明天收盤後開始判斷出場。"
		return out
	}
	pos := &Position{Stock: idx, EntryDay: entry, EntryPrice: h.EntryPrice, Shares: float64(h.Shares)}
	out.HeldDays = t - entry + 1
	out.Return = positionReturn(s, pos, t)
	if math.IsNaN(out.Return) {
		out.Return = 0
	}
	if reason, sell := checkExit(ev, p, s, pos, t); sell {
		out.Action, out.Reason = "sell", reason
		return out
	}
	out.Reason = fmt.Sprintf("出場條件都還沒觸發，續抱。已持有 %d / %d 個交易日。", out.HeldDays, out.MaxHoldDays)
	return out
}
