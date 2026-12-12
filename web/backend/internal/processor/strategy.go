package processor

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Alonza0314/quant-tranc/web/backend/internal/market"
	"github.com/Alonza0314/quant-tranc/web/backend/internal/quant"
	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

const (
	defaultCapital  = 1_000_000
	maxPlans        = 6
	maxPlanPosition = 20
)

// StartHistorySync loads the stored history and keeps it up to date in the background.
func (p *Processor) StartHistorySync() { p.history.Start() }

func (p *Processor) GetStrategies() *model.ResponseStrategies {
	out := &model.ResponseStrategies{Strategies: []model.StrategyInfo{}}
	for _, st := range quant.Strategies() {
		out.Strategies = append(out.Strategies, st.Info())
	}
	return out
}

func (p *Processor) Simulate(id string, req *model.RequestSimulate) (*model.ResponseSimulate, *model.ErrorDetail) {
	st, ok := quant.StrategyByID(id)
	if !ok {
		return nil, &model.ErrorDetail{HttpStatus: http.StatusNotFound, Detail: "找不到這個策略"}
	}
	panel := p.history.Panel()
	started := time.Now()
	res, err := quant.Simulate(panel, st, req.Params, quant.SimConfig{
		Capital: req.Capital, MaxPositions: req.MaxPositions, OddLot: req.OddLot, Days: req.Days,
	})
	if errors.Is(err, quant.ErrNotEnoughHistory) {
		need := st.Warmup(req.Params) + 20
		return nil, &model.ErrorDetail{HttpStatus: http.StatusConflict, Detail: fmt.Sprintf(
			"歷史資料還不夠：這個策略至少需要 %d 個交易日，目前只有 %d 個，背景下載完成後再試。", need, len(panel.Dates))}
	}
	if err != nil {
		p.ProcLog.Errorf("Failed to simulate %s: %v", id, err)
		return nil, &model.ErrorDetail{HttpStatus: http.StatusInternalServerError, Detail: "模擬失敗"}
	}
	p.ProcLog.Debugf("Simulated %s over %s..%s in %v", id, res.StartDate, res.EndDate, time.Since(started))
	return &model.ResponseSimulate{Rules: st.Rules(req.Params), Result: *res}, nil
}

func (p *Processor) GetSettings() (*model.Settings, *model.ErrorDetail) {
	s, err := p.SystemContext.GetSettings()
	if err != nil {
		p.ProcLog.Errorf("Failed to load settings: %v", err)
		return nil, &model.ErrorDetail{HttpStatus: http.StatusInternalServerError, Detail: "讀取設定失敗"}
	}
	if s == nil {
		s = &model.Settings{Capital: defaultCapital, OddLot: true}
	}
	if s.Plans == nil {
		s.Plans = []model.Plan{}
	}
	return s, nil
}

func validateSettings(s *model.Settings) string {
	if s.Capital <= 0 {
		return "資金必須大於 0"
	}
	if len(s.Plans) > maxPlans {
		return fmt.Sprintf("最多同時套用 %d 個策略", maxPlans)
	}
	seen := map[string]bool{}
	total := 0.0
	for _, pl := range s.Plans {
		st, ok := quant.StrategyByID(pl.StrategyID)
		if !ok {
			return "找不到策略 " + pl.StrategyID
		}
		if seen[pl.StrategyID] {
			return st.Name + " 重複套用了"
		}
		seen[pl.StrategyID] = true
		if pl.AllocationPct <= 0 {
			return st.Name + " 的資金比例必須大於 0"
		}
		if pl.MaxPositions < 1 || pl.MaxPositions > maxPlanPosition {
			return fmt.Sprintf("%s 的持股檔數要在 1 到 %d 之間", st.Name, maxPlanPosition)
		}
		total += pl.AllocationPct
	}
	if total > 100.0001 {
		return fmt.Sprintf("各策略的資金比例加起來是 %.0f%%，超過 100%%", total)
	}
	return ""
}

func (p *Processor) PutSettings(s *model.Settings) (*model.Settings, *model.ErrorDetail) {
	if s.Plans == nil {
		s.Plans = []model.Plan{}
	}
	if msg := validateSettings(s); msg != "" {
		return nil, &model.ErrorDetail{HttpStatus: http.StatusBadRequest, Detail: msg}
	}
	for i := range s.Plans {
		st, _ := quant.StrategyByID(s.Plans[i].StrategyID)
		s.Plans[i].Params = st.WithDefaults(s.Plans[i].Params)
	}
	if err := p.SystemContext.SaveSettings(s); err != nil {
		p.ProcLog.Errorf("Failed to save settings: %v", err)
		return nil, &model.ErrorDetail{HttpStatus: http.StatusInternalServerError, Detail: "儲存設定失敗"}
	}
	return s, nil
}

func (p *Processor) GetRecommendations() (*model.ResponseRecommendations, *model.ErrorDetail) {
	settings, errDetail := p.GetSettings()
	if errDetail != nil {
		return nil, errDetail
	}
	holdings, err := p.ListHoldings()
	if err != nil {
		p.ProcLog.Errorf("Failed to load holdings: %v", err)
		return nil, &model.ErrorDetail{HttpStatus: http.StatusInternalServerError, Detail: "讀取持股失敗"}
	}

	plans, inputs := planInputs(settings), holdingInputs(holdings)
	resp := &model.ResponseRecommendations{
		Settings: *settings,
		History:  p.history.Status(),
		Recommendations: model.Recommendations{
			Plans: []model.PlanSummary{}, Buys: []model.BuyRecommendation{}, Holdings: []model.HoldingRecommendation{},
		},
	}
	panel := p.history.Panel()
	if len(panel.Dates) == 0 {
		return resp, nil
	}
	started := time.Now()
	resp.Recommendations = *quant.Recommend(panel, plans, inputs, settings.Capital, settings.OddLot)
	p.ProcLog.Debugf("Recommendations for %s in %v", resp.Recommendations.Date, time.Since(started))
	return resp, nil
}

func planInputs(settings *model.Settings) []quant.PlanInput {
	plans := make([]quant.PlanInput, 0, len(settings.Plans))
	for _, pl := range settings.Plans {
		if st, ok := quant.StrategyByID(pl.StrategyID); ok {
			plans = append(plans, quant.PlanInput{Strategy: st, Params: pl.Params, AllocationPct: pl.AllocationPct, MaxPositions: pl.MaxPositions})
		}
	}
	return plans
}

func holdingInputs(holdings []model.Holding) []quant.HoldingInput {
	inputs := make([]quant.HoldingInput, 0, len(holdings))
	for _, h := range holdings {
		inputs = append(inputs, quant.HoldingInput{ID: h.ID, Code: h.Code, StrategyID: h.StrategyID, EntryDate: h.EntryDate, EntryPrice: h.EntryPrice, Shares: h.Shares})
	}
	return inputs
}

// GetSignalDetail explains one stock under one strategy at the last close,
// with the plan's params when the strategy is applied, and places it in
// today's list: a buy, a backup, a holding to keep or sell, or neither.
func (p *Processor) GetSignalDetail(strategyID, rawCode string) (*model.SignalDetail, *model.ErrorDetail) {
	st, ok := quant.StrategyByID(strategyID)
	if !ok {
		return nil, &model.ErrorDetail{HttpStatus: http.StatusNotFound, Detail: "找不到這個策略"}
	}
	code, errDetail := parseStockCode(rawCode)
	if errDetail != nil {
		return nil, errDetail
	}
	panel := p.history.Panel()
	if len(panel.Dates) == 0 {
		return nil, &model.ErrorDetail{HttpStatus: http.StatusConflict, Detail: "歷史收盤資料還在下載，請稍後再試"}
	}
	settings, errDetail := p.GetSettings()
	if errDetail != nil {
		return nil, errDetail
	}
	holdings, err := p.ListHoldings()
	if err != nil {
		p.ProcLog.Errorf("Failed to load holdings: %v", err)
		return nil, &model.ErrorDetail{HttpStatus: http.StatusInternalServerError, Detail: "讀取持股失敗"}
	}

	var params quant.Params
	applied := false
	for _, pl := range settings.Plans {
		if pl.StrategyID == st.ID {
			params, applied = pl.Params, true
		}
	}
	entryPrice := 0.0
	for _, h := range holdings {
		if h.Code == code && h.StrategyID == st.ID {
			entryPrice = h.EntryPrice
		}
	}

	started := time.Now()
	d, err := quant.Explain(panel, st, params, code, entryPrice)
	if errors.Is(err, quant.ErrUnknownStock) {
		return nil, &model.ErrorDetail{HttpStatus: http.StatusNotFound, Detail: "歷史資料裡沒有這檔股票"}
	}
	if err != nil {
		p.ProcLog.Errorf("Failed to explain %s under %s: %v", code, st.ID, err)
		return nil, &model.ErrorDetail{HttpStatus: http.StatusInternalServerError, Detail: "無法分析這檔股票"}
	}
	d.PlanApplied = applied

	// where it stands in today's list, the same list 今日推薦 shows
	rec := quant.Recommend(panel, planInputs(settings), holdingInputs(holdings), settings.Capital, settings.OddLot)
	for i := range rec.Holdings {
		if h := &rec.Holdings[i]; h.Code == code && h.StrategyID == st.ID {
			d.Status, d.Holding, d.Reason = h.Action, h, h.Reason
		}
	}
	if d.Holding == nil {
		for _, b := range rec.Buys {
			if b.Code != code || b.StrategyID != st.ID {
				continue
			}
			d.Status = "buy"
			if b.Backup {
				d.Status = "backup"
			}
			d.Reason, d.Metrics = b.Reason, b.Metrics
			for _, pl := range rec.Plans {
				if pl.StrategyID == st.ID {
					d.Order = &model.SignalOrder{PerPosition: pl.PerPosition, Shares: b.Shares, Amount: b.Amount, OddLot: settings.OddLot}
				}
			}
		}
	}
	p.ProcLog.Debugf("Signal detail %s/%s in %v", st.ID, code, time.Since(started))
	return d, nil
}

func (p *Processor) GetHistoryStatus() *model.HistoryStatus {
	st := p.history.Status()
	return &st
}

func (p *Processor) GetHoldings() (*model.ResponseHoldings, *model.ErrorDetail) {
	holdings, err := p.ListHoldings()
	if err != nil {
		p.ProcLog.Errorf("Failed to load holdings: %v", err)
		return nil, &model.ErrorDetail{HttpStatus: http.StatusInternalServerError, Detail: "讀取持股失敗"}
	}
	// a holding added while the history was still loading has no name yet
	pn := p.history.Panel()
	for i := range holdings {
		if holdings[i].Name == "" {
			if st, ok := pn.Stock(holdings[i].Code); ok {
				holdings[i].Name = st.Name
			}
		}
	}
	return &model.ResponseHoldings{Holdings: holdings}, nil
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (p *Processor) AddHolding(req *model.RequestHolding) (*model.Holding, *model.ErrorDetail) {
	code, errDetail := parseStockCode(req.Code)
	if errDetail != nil {
		return nil, errDetail
	}
	if _, ok := quant.StrategyByID(req.StrategyID); !ok {
		return nil, &model.ErrorDetail{HttpStatus: http.StatusBadRequest, Detail: "找不到策略 " + req.StrategyID}
	}
	entry, err := time.ParseInLocation("2006-01-02", req.EntryDate, market.Taipei)
	if err != nil {
		return nil, &model.ErrorDetail{HttpStatus: http.StatusBadRequest, Detail: "買進日期格式應為 YYYY-MM-DD"}
	}
	if entry.After(time.Now().In(market.Taipei)) {
		return nil, &model.ErrorDetail{HttpStatus: http.StatusBadRequest, Detail: "買進日期不能是未來"}
	}
	h := &model.Holding{
		ID: newID(), Code: code, StrategyID: req.StrategyID, EntryDate: req.EntryDate,
		EntryPrice: req.EntryPrice, Shares: req.Shares, CreatedAt: time.Now(),
	}
	if s, ok := p.history.Panel().Stock(code); ok {
		h.Name = s.Name
	}
	if err := p.SaveHolding(h); err != nil {
		p.ProcLog.Errorf("Failed to save holding: %v", err)
		return nil, &model.ErrorDetail{HttpStatus: http.StatusInternalServerError, Detail: "儲存持股失敗"}
	}
	return h, nil
}

func (p *Processor) RemoveHolding(id string) *model.ErrorDetail {
	h, err := p.GetHolding(id)
	if err != nil {
		p.ProcLog.Errorf("Failed to load holding: %v", err)
		return &model.ErrorDetail{HttpStatus: http.StatusInternalServerError, Detail: "讀取持股失敗"}
	}
	if h == nil {
		return &model.ErrorDetail{HttpStatus: http.StatusNotFound, Detail: "找不到這筆持股"}
	}
	if err := p.DeleteHolding(id); err != nil {
		p.ProcLog.Errorf("Failed to delete holding: %v", err)
		return &model.ErrorDetail{HttpStatus: http.StatusInternalServerError, Detail: "刪除持股失敗"}
	}
	return nil
}
