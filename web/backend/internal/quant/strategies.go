package quant

import (
	"fmt"
	"math"
)

// The strategy library. Each one documents its rules, where it comes from,
// what market it suits and how it fails, so the user can judge it before
// applying it.

func init() {
	register(maCross)
	register(breakout)
	register(volAdjMomentum)
	register(valueYield)
	register(rsiPullback)
	register(bollingerRebound)
}

// perStock collects candidates from a per-stock entry test.
func perStock(pn *Panel, p Params, t int, test func(i int, s *Series) (Candidate, bool)) []Candidate {
	out := []Candidate{}
	for i, s := range pn.Stocks {
		if !eligible(s, t, p) {
			continue
		}
		if c, ok := test(i, s); ok {
			c.Stock = i
			out = append(out, c)
		}
	}
	return sortCandidates(out)
}

func volumeRatio(s *Series, t int) float64 {
	avg := avgOver(s.Volume, t-1, 20)
	if math.IsNaN(avg) || avg == 0 || math.IsNaN(s.Volume[t]) {
		return nan
	}
	return s.Volume[t] / avg
}

// ---------------------------------------------------------------- trend

type maCrossEval struct {
	pn         *Panel
	p          Params
	fast, slow [][]float64
}

var maCross = &Strategy{
	ID:       "ma-cross",
	Name:     "均線黃金交叉",
	Category: "趨勢",
	Summary:  "短期均線向上穿過長期均線、且成交量放大時買進，跌破長期均線時賣出。最經典的趨勢跟隨規則。",
	Fits:     "有明確漲勢的市場；盤整時容易反覆進出、被手續費侵蝕。",
	Risks:    "訊號落後，買在漲了一段之後；盤整期假突破多。",
	Sources: []Source{
		{Title: "Golden cross（Wikipedia）", URL: "https://en.wikipedia.org/wiki/Golden_cross"},
	},
	Params: append([]Param{
		{Key: "fast", Label: "短均線", Unit: "日", Min: 5, Max: 60, Step: 1, Default: 20},
		{Key: "slow", Label: "長均線", Unit: "日", Min: 20, Max: 240, Step: 5, Default: 60},
		{Key: "volRatio", Label: "成交量放大倍數", Unit: "倍", Help: "當天成交量至少是 20 日均量的幾倍", Min: 1, Max: 5, Step: 0.1, Default: 1.5},
	}, holdingParams(60, 8, 0)...),
	warmup: func(p Params) int { return int(p["slow"]) },
	rules: func(p Params) []string {
		return append([]string{
			fmt.Sprintf("買進：%.0f 日均線今天由下往上穿過 %.0f 日均線，收盤在短均線之上，且成交量是 20 日均量的 %.1f 倍以上。", p["fast"], p["slow"], p["volRatio"]),
			fmt.Sprintf("賣出：%.0f 日均線跌回 %.0f 日均線之下，或收盤跌破 %.0f 日均線。", p["fast"], p["slow"], p["slow"]),
			"同一天有多檔符合時，成交量放大越多的越優先。",
		}, holdingRules(p)...)
	},
	prepare: func(pn *Panel, p Params) evaluator {
		e := &maCrossEval{pn: pn, p: p}
		for _, s := range pn.Stocks {
			e.fast = append(e.fast, sma(s.Adj, int(p["fast"])))
			e.slow = append(e.slow, sma(s.Adj, int(p["slow"])))
		}
		return e
	},
}

func (e *maCrossEval) candidates(t int) []Candidate {
	if t < 1 {
		return nil
	}
	return perStock(e.pn, e.p, t, func(i int, s *Series) (Candidate, bool) {
		f, sl := e.fast[i], e.slow[i]
		if !(f[t-1] <= sl[t-1] && f[t] > sl[t] && s.Adj[t] > f[t]) {
			return Candidate{}, false
		}
		vr := volumeRatio(s, t)
		if math.IsNaN(vr) || vr < e.p["volRatio"] {
			return Candidate{}, false
		}
		return Candidate{
			Score:  vr,
			Reason: fmt.Sprintf("%.0f 日均線今天向上穿過 %.0f 日均線，成交量是平常的 %.1f 倍，短期趨勢轉強。", e.p["fast"], e.p["slow"], vr),
			Metrics: []Metric{
				{Label: fmt.Sprintf("%.0f 日均線", e.p["fast"]), Value: price(f[t] / s.Factor[t])},
				{Label: fmt.Sprintf("%.0f 日均線", e.p["slow"]), Value: price(sl[t] / s.Factor[t])},
				{Label: "量比", Value: fmt.Sprintf("%.1f 倍", vr)},
			},
		}, true
	})
}

func (e *maCrossEval) exit(pos *Position, t int) (string, bool) {
	f, sl, adj := e.fast[pos.Stock][t], e.slow[pos.Stock][t], e.pn.Stocks[pos.Stock].Adj[t]
	switch {
	case f < sl:
		return fmt.Sprintf("%.0f 日均線跌破 %.0f 日均線，趨勢轉弱。", e.p["fast"], e.p["slow"]), true
	case adj < sl:
		return fmt.Sprintf("收盤跌破 %.0f 日均線。", e.p["slow"]), true
	}
	return "", false
}

type breakoutEval struct {
	pn       *Panel
	p        Params
	high, lo [][]float64
}

var breakout = &Strategy{
	ID:       "breakout",
	Name:     "突破新高",
	Category: "趨勢",
	Summary:  "收盤創 N 日新高且帶量時買進，跌破 M 日新低時賣出。源自唐奇安通道與海龜交易法。",
	Fits:     "強勢股、產業題材發酵的時期。",
	Risks:    "勝率通常不到一半，靠少數大賺的交易撐起報酬；突破失敗時容易追高。",
	Sources: []Source{
		{Title: "Donchian channel（Wikipedia）", URL: "https://en.wikipedia.org/wiki/Donchian_channel"},
	},
	Params: append([]Param{
		{Key: "entryDays", Label: "創新高天數", Unit: "日", Min: 20, Max: 250, Step: 5, Default: 55},
		{Key: "exitDays", Label: "跌破新低天數", Unit: "日", Min: 5, Max: 120, Step: 5, Default: 20},
		{Key: "volRatio", Label: "成交量放大倍數", Unit: "倍", Min: 1, Max: 5, Step: 0.1, Default: 1.5},
	}, holdingParams(120, 10, 0)...),
	warmup: func(p Params) int { return int(max(p["entryDays"], p["exitDays"])) },
	rules: func(p Params) []string {
		return append([]string{
			fmt.Sprintf("買進：收盤價高於過去 %.0f 個交易日的最高收盤價，且成交量是 20 日均量的 %.1f 倍以上。", p["entryDays"], p["volRatio"]),
			fmt.Sprintf("賣出：收盤跌破過去 %.0f 個交易日的最低收盤價。", p["exitDays"]),
			"同一天有多檔符合時，成交量放大越多的越優先。",
		}, holdingRules(p)...)
	},
	prepare: func(pn *Panel, p Params) evaluator {
		e := &breakoutEval{pn: pn, p: p}
		for _, s := range pn.Stocks {
			e.high = append(e.high, priorMax(s.Adj, int(p["entryDays"])))
			e.lo = append(e.lo, priorMin(s.Adj, int(p["exitDays"])))
		}
		return e
	},
}

func (e *breakoutEval) candidates(t int) []Candidate {
	return perStock(e.pn, e.p, t, func(i int, s *Series) (Candidate, bool) {
		h := e.high[i][t]
		if math.IsNaN(h) || s.Adj[t] <= h {
			return Candidate{}, false
		}
		vr := volumeRatio(s, t)
		if math.IsNaN(vr) || vr < e.p["volRatio"] {
			return Candidate{}, false
		}
		return Candidate{
			Score:  vr,
			Reason: fmt.Sprintf("收盤創 %.0f 日新高，突破前高 %s，成交量是平常的 %.1f 倍。", e.p["entryDays"], price(h/s.Factor[t]), vr),
			Metrics: []Metric{
				{Label: "前高", Value: price(h / s.Factor[t])},
				{Label: "突破幅度", Value: pct(s.Adj[t]/h - 1)},
				{Label: "量比", Value: fmt.Sprintf("%.1f 倍", vr)},
			},
		}, true
	})
}

func (e *breakoutEval) exit(pos *Position, t int) (string, bool) {
	lo := e.lo[pos.Stock][t]
	if !math.IsNaN(lo) && e.pn.Stocks[pos.Stock].Adj[t] < lo {
		return fmt.Sprintf("收盤跌破 %.0f 日最低價。", e.p["exitDays"]), true
	}
	return "", false
}

// ---------------------------------------------------------------- momentum

type vamEval struct {
	pn      *Panel
	p       Params
	ret     [][]float64
	vol     [][]float64
	taiexMA []float64
	ranks   map[int]map[int]int
	scored  map[int][]Candidate
}

var volAdjMomentum = &Strategy{
	ID:       "vol-momentum",
	Name:     "波動度調整動能",
	Category: "動能",
	Summary:  "買進近一個月漲得「穩」的股票：用報酬除以波動度排名，只在大盤站上季線時進場。台股單純追漲效果不穩，研究顯示加上波動度調整與大盤濾網後明顯改善。",
	Fits:     "多頭或溫和上漲的市場。",
	Risks:    "行情急轉時，強勢股回檔最深；排名變動快，換手率高、成本高。",
	Sources: []Source{
		{Title: "TEJ：波動率調整動能策略（台灣中型 100）", URL: "https://today.line.me/tw/v3/article/eL5pGnB"},
		{Title: "Time-series and cross-sectional momentum in Taiwan（MDPI, 2025）", URL: "https://www.mdpi.com/1911-8074/19/7/462"},
		{Title: "Momentum in Taiwan: market states（MPRA）", URL: "https://mpra.ub.uni-muenchen.de/37281/1/MPRA_paper_37281.pdf"},
	},
	Params: append([]Param{
		{Key: "lookback", Label: "動能計算期間", Unit: "交易日", Min: 10, Max: 120, Step: 1, Default: 21},
		{Key: "top", Label: "買進排名前幾名", Unit: "名", Min: 3, Max: 50, Step: 1, Default: 10},
		{Key: "exitRank", Label: "掉出前幾名就賣", Unit: "名", Min: 5, Max: 200, Step: 1, Default: 40},
		{Key: "marketFilter", Label: "大盤濾網", Unit: "", Help: "開啟時，加權指數在季線（60 日均線）之下就不開新倉", Min: 0, Max: 1, Step: 1, Default: 1},
	}, holdingParams(20, 10, 0)...),
	warmup: func(p Params) int { return int(max(p["lookback"], 60)) },
	rules: func(p Params) []string {
		out := []string{
			fmt.Sprintf("每天計算每檔股票近 %.0f 個交易日的報酬 ÷ 同期日報酬標準差，只看報酬為正的股票，由高到低排名。", p["lookback"]),
			fmt.Sprintf("買進：排名前 %.0f 名。", p["top"]),
			fmt.Sprintf("賣出：排名掉到第 %.0f 名之後。", p["exitRank"]),
		}
		if p["marketFilter"] >= 0.5 {
			out = append(out, "加權指數收在 60 日均線之下時，不開新倉。")
		}
		return append(out, holdingRules(p)...)
	},
	prepare: func(pn *Panel, p Params) evaluator {
		e := &vamEval{pn: pn, p: p, taiexMA: sma(pn.Taiex, 60), ranks: map[int]map[int]int{}, scored: map[int][]Candidate{}}
		n := int(p["lookback"])
		for _, s := range pn.Stocks {
			r := nanSlice(len(s.Adj))
			for t := n; t < len(s.Adj); t++ {
				if s.Adj[t-n] > 0 {
					r[t] = s.Adj[t]/s.Adj[t-n] - 1
				}
			}
			e.ret = append(e.ret, r)
			e.vol = append(e.vol, returnStd(s.Adj, n))
		}
		return e
	},
}

// ranked scores every eligible stock on day t, best first.
func (e *vamEval) ranked(t int) []Candidate {
	if c, ok := e.scored[t]; ok {
		return c
	}
	out := perStock(e.pn, e.p, t, func(i int, s *Series) (Candidate, bool) {
		r, v := e.ret[i][t], e.vol[i][t]
		if math.IsNaN(r) || math.IsNaN(v) || v == 0 || r <= 0 {
			return Candidate{}, false
		}
		return Candidate{Score: r / v}, true
	})
	ranks := map[int]int{}
	for k := range out {
		ranks[out[k].Stock] = k + 1
	}
	e.scored[t], e.ranks[t] = out, ranks
	return out
}

func (e *vamEval) marketUp(t int) bool {
	if e.p["marketFilter"] < 0.5 {
		return true
	}
	return !math.IsNaN(e.taiexMA[t]) && e.pn.Taiex[t] > e.taiexMA[t]
}

func (e *vamEval) idleReason(t int) string {
	if e.marketUp(t) {
		return ""
	}
	return fmt.Sprintf("大盤濾網：加權指數 %.0f 點在季線 %.0f 點之下，先不開新倉，等大盤站回季線。", e.pn.Taiex[t], e.taiexMA[t])
}

func (e *vamEval) candidates(t int) []Candidate {
	if !e.marketUp(t) {
		return nil
	}
	all := e.ranked(t)
	top := min(int(e.p["top"]), len(all))
	out := make([]Candidate, 0, top)
	for k, c := range all[:top] {
		i := c.Stock
		c.Reason = fmt.Sprintf("近 %.0f 日上漲 %s，走勢穩定（波動度調整後動能排名第 %d）", e.p["lookback"], pct(e.ret[i][t]), k+1)
		if e.p["marketFilter"] >= 0.5 {
			c.Reason += "，且大盤在季線之上"
		}
		c.Reason += "。"
		c.Metrics = []Metric{
			{Label: fmt.Sprintf("%.0f 日報酬", e.p["lookback"]), Value: pct(e.ret[i][t])},
			{Label: "日波動度", Value: fmt.Sprintf("%.2f%%", e.vol[i][t]*100)},
			{Label: "動能排名", Value: fmt.Sprintf("%d / %d", k+1, len(all))},
		}
		out = append(out, c)
	}
	return out
}

func (e *vamEval) exit(pos *Position, t int) (string, bool) {
	e.ranked(t)
	rank, ok := e.ranks[t][pos.Stock]
	if !ok {
		return "近期報酬轉負或流動性不足，已不在動能排名內。", true
	}
	if rank > int(e.p["exitRank"]) {
		return fmt.Sprintf("動能排名掉到第 %d 名（門檻 %.0f 名）。", rank, e.p["exitRank"]), true
	}
	return "", false
}

// ---------------------------------------------------------------- value

type valueEval struct {
	pn    *Panel
	p     Params
	trend [][]float64
}

var valueYield = &Strategy{
	ID:       "value-yield",
	Name:     "低本益比高殖利率",
	Category: "價值與高股息",
	Summary:  "挑本益比低、殖利率高、股價淨值比低的股票，並要求股價站上半年線，避開基本面轉差、越跌越便宜的「價值陷阱」。換股慢、交易少。",
	Fits:     "盤整或空頭時抗跌；適合想領股息、不想常換股的人。",
	Risks:    "強勢多頭時常落後大盤；殖利率是用過去的股利算的，公司獲利衰退時會失準。",
	Sources: []Source{
		{Title: "TEJ：基石價值策略移植台股", URL: "https://today.line.me/tw/v3/article/PG3EB1R"},
		{Title: "鉅亨：高現金殖利率低估股策略", URL: "https://hao.cnyes.com/post/6482"},
	},
	Params: append([]Param{
		{Key: "maxPE", Label: "本益比上限", Unit: "倍", Min: 5, Max: 30, Step: 0.5, Default: 15},
		{Key: "minYield", Label: "殖利率下限", Unit: "%", Min: 2, Max: 10, Step: 0.5, Default: 5},
		{Key: "maxPB", Label: "股價淨值比上限", Unit: "倍", Min: 0.5, Max: 5, Step: 0.1, Default: 1.5},
		{Key: "exitYield", Label: "殖利率低於此值就賣", Unit: "%", Min: 1, Max: 8, Step: 0.5, Default: 3.5},
		{Key: "trendFilter", Label: "要求站上半年線", Unit: "", Help: "開啟時，股價須在 120 日均線（半年線）之上才買", Min: 0, Max: 1, Step: 1, Default: 1},
	}, holdingParams(120, 15, 0)...),
	warmup: func(Params) int { return 120 },
	rules: func(p Params) []string {
		out := []string{
			fmt.Sprintf("買進：本益比 %.1f 倍以下（且為正）、殖利率 %.1f%% 以上、股價淨值比 %.1f 倍以下。", p["maxPE"], p["minYield"], p["maxPB"]),
		}
		if p["trendFilter"] >= 0.5 {
			out = append(out, "股價必須在 120 日均線之上，避開越跌越便宜的價值陷阱。")
		}
		out = append(out,
			"同一天有多檔符合時，殖利率越高越優先。",
			fmt.Sprintf("賣出：殖利率降到 %.1f%% 以下（股價漲多了），或本益比超過上限的 1.5 倍。", p["exitYield"]),
		)
		return append(out, holdingRules(p)...)
	},
	prepare: func(pn *Panel, p Params) evaluator {
		e := &valueEval{pn: pn, p: p}
		for _, s := range pn.Stocks {
			e.trend = append(e.trend, sma(s.Adj, 120))
		}
		return e
	},
}

func (e *valueEval) candidates(t int) []Candidate {
	return perStock(e.pn, e.p, t, func(i int, s *Series) (Candidate, bool) {
		pe, dy, pb := s.PE[t], s.Yield[t], s.PB[t]
		if math.IsNaN(pe) || math.IsNaN(dy) || math.IsNaN(pb) || pe <= 0 || pe > e.p["maxPE"] || dy < e.p["minYield"] || pb > e.p["maxPB"] {
			return Candidate{}, false
		}
		if e.p["trendFilter"] >= 0.5 && !(s.Adj[t] > e.trend[i][t]) {
			return Candidate{}, false
		}
		return Candidate{
			Score:  dy,
			Reason: fmt.Sprintf("本益比 %.1f 倍、殖利率 %.1f%%、股價淨值比 %.2f 倍，估值便宜且股價在半年線之上。", pe, dy, pb),
			Metrics: []Metric{
				{Label: "本益比", Value: fmt.Sprintf("%.1f 倍", pe)},
				{Label: "殖利率", Value: fmt.Sprintf("%.1f%%", dy)},
				{Label: "股價淨值比", Value: fmt.Sprintf("%.2f 倍", pb)},
			},
		}, true
	})
}

func (e *valueEval) exit(pos *Position, t int) (string, bool) {
	s := e.pn.Stocks[pos.Stock]
	switch {
	case !math.IsNaN(s.Yield[t]) && s.Yield[t] < e.p["exitYield"]:
		return fmt.Sprintf("殖利率降到 %.1f%%，已經不便宜。", s.Yield[t]), true
	case !math.IsNaN(s.PE[t]) && s.PE[t] > e.p["maxPE"]*1.5:
		return fmt.Sprintf("本益比升到 %.1f 倍，超過上限的 1.5 倍。", s.PE[t]), true
	}
	return "", false
}

// ---------------------------------------------------------------- mean reversion

type rsiEval struct {
	pn          *Panel
	p           Params
	rsi, trend  [][]float64
	exitAverage [][]float64
}

var rsiPullback = &Strategy{
	ID:       "rsi-pullback",
	Name:     "多頭股短線超賣",
	Category: "均值回歸",
	Summary:  "只挑長期趨勢向上（站上 200 日均線）的股票，等它短線急跌、RSI(2) 跌到極低時買進，反彈站回 5 日均線就賣。Larry Connors 的經典短線規則。",
	Fits:     "長期多頭中的短線回檔；持有時間短，通常幾天。",
	Risks:    "遇到真正的趨勢反轉會接到下跌的刀；交易次數多，成本影響大。",
	Sources: []Source{
		{Title: "Relative strength index（Wikipedia）", URL: "https://en.wikipedia.org/wiki/Relative_strength_index"},
		{Title: "Larry Connors & Cesar Alvarez, Short Term Trading Strategies That Work (2008)", URL: "https://en.wikipedia.org/wiki/Larry_Connors"},
	},
	Params: append([]Param{
		{Key: "rsiDays", Label: "RSI 天數", Unit: "日", Min: 2, Max: 14, Step: 1, Default: 2},
		{Key: "buyBelow", Label: "RSI 低於此值買進", Unit: "", Min: 1, Max: 40, Step: 1, Default: 10},
		{Key: "trendDays", Label: "長期趨勢均線", Unit: "日", Min: 50, Max: 250, Step: 10, Default: 200},
		{Key: "exitMA", Label: "站回幾日均線就賣", Unit: "日", Min: 3, Max: 20, Step: 1, Default: 5},
	}, holdingParams(10, 8, 0)...),
	warmup: func(p Params) int { return int(p["trendDays"]) },
	rules: func(p Params) []string {
		return append([]string{
			fmt.Sprintf("買進：收盤在 %.0f 日均線之上（長期多頭），且 RSI(%.0f) 低於 %.0f（短線超賣）。", p["trendDays"], p["rsiDays"], p["buyBelow"]),
			fmt.Sprintf("賣出：收盤站回 %.0f 日均線之上。", p["exitMA"]),
			"同一天有多檔符合時，RSI 越低越優先。",
		}, holdingRules(p)...)
	},
	prepare: func(pn *Panel, p Params) evaluator {
		e := &rsiEval{pn: pn, p: p}
		for _, s := range pn.Stocks {
			e.rsi = append(e.rsi, rsi(s.Adj, int(p["rsiDays"])))
			e.trend = append(e.trend, sma(s.Adj, int(p["trendDays"])))
			e.exitAverage = append(e.exitAverage, sma(s.Adj, int(p["exitMA"])))
		}
		return e
	},
}

func (e *rsiEval) candidates(t int) []Candidate {
	return perStock(e.pn, e.p, t, func(i int, s *Series) (Candidate, bool) {
		r, tr := e.rsi[i][t], e.trend[i][t]
		if math.IsNaN(r) || math.IsNaN(tr) || s.Adj[t] <= tr || r >= e.p["buyBelow"] {
			return Candidate{}, false
		}
		return Candidate{
			Score:  -r,
			Reason: fmt.Sprintf("股價在 %.0f 日均線之上、長期趨勢向上，但 RSI(%.0f) 只剩 %.1f，短線跌過頭，等反彈。", e.p["trendDays"], e.p["rsiDays"], r),
			Metrics: []Metric{
				{Label: fmt.Sprintf("RSI(%.0f)", e.p["rsiDays"]), Value: fmt.Sprintf("%.1f", r)},
				{Label: fmt.Sprintf("距 %.0f 日均線", e.p["trendDays"]), Value: pct(s.Adj[t]/tr - 1)},
			},
		}, true
	})
}

func (e *rsiEval) exit(pos *Position, t int) (string, bool) {
	ma := e.exitAverage[pos.Stock][t]
	if !math.IsNaN(ma) && e.pn.Stocks[pos.Stock].Adj[t] > ma {
		return fmt.Sprintf("收盤站回 %.0f 日均線，反彈達成。", e.p["exitMA"]), true
	}
	return "", false
}

type bollEval struct {
	pn           *Panel
	p            Params
	mid, lower   [][]float64
	trend        [][]float64
	trendLookbck int
}

var bollingerRebound = &Strategy{
	ID:       "bollinger-rebound",
	Name:     "布林通道下緣反彈",
	Category: "均值回歸",
	Summary:  "股價跌破布林通道下緣後重新站回時買進，回到中線（20 日均線）就賣。只做長期均線仍在上升的股票。",
	Fits:     "區間震盪的市場。",
	Risks:    "趨勢真的轉空時，下緣會一路被跌破；單筆獲利小，要靠勝率。",
	Sources: []Source{
		{Title: "Bollinger Bands（Wikipedia）", URL: "https://en.wikipedia.org/wiki/Bollinger_Bands"},
	},
	Params: append([]Param{
		{Key: "days", Label: "通道天數", Unit: "日", Min: 10, Max: 60, Step: 1, Default: 20},
		{Key: "width", Label: "通道寬度", Unit: "倍標準差", Min: 1, Max: 3, Step: 0.1, Default: 2},
		{Key: "trendDays", Label: "長期均線", Unit: "日", Min: 60, Max: 250, Step: 10, Default: 120},
	}, holdingParams(15, 8, 0)...),
	warmup: func(p Params) int { return int(p["trendDays"]) + 20 },
	rules: func(p Params) []string {
		return append([]string{
			fmt.Sprintf("買進：前一天收盤在布林通道下緣（%.0f 日均線減 %.1f 倍標準差）之下，今天收盤重新站回下緣之上，且 %.0f 日均線比一個月前高。", p["days"], p["width"], p["trendDays"]),
			fmt.Sprintf("賣出：收盤回到通道中線（%.0f 日均線）之上。", p["days"]),
			"同一天有多檔符合時，離中線越遠（反彈空間越大）越優先。",
		}, holdingRules(p)...)
	},
	prepare: func(pn *Panel, p Params) evaluator {
		e := &bollEval{pn: pn, p: p, trendLookbck: 20}
		n := int(p["days"])
		for _, s := range pn.Stocks {
			mid, sd := sma(s.Adj, n), stddev(s.Adj, n)
			lower := nanSlice(len(mid))
			for t := range mid {
				lower[t] = mid[t] - p["width"]*sd[t]
			}
			e.mid = append(e.mid, mid)
			e.lower = append(e.lower, lower)
			e.trend = append(e.trend, sma(s.Adj, int(p["trendDays"])))
		}
		return e
	},
}

func (e *bollEval) candidates(t int) []Candidate {
	if t < e.trendLookbck {
		return nil
	}
	return perStock(e.pn, e.p, t, func(i int, s *Series) (Candidate, bool) {
		lo, mid, tr := e.lower[i], e.mid[i][t], e.trend[i]
		if math.IsNaN(lo[t-1]) || math.IsNaN(tr[t]) || math.IsNaN(tr[t-e.trendLookbck]) {
			return Candidate{}, false
		}
		if !(s.Adj[t-1] < lo[t-1] && s.Adj[t] > lo[t] && tr[t] > tr[t-e.trendLookbck]) {
			return Candidate{}, false
		}
		room := mid/s.Adj[t] - 1
		return Candidate{
			Score:  room,
			Reason: fmt.Sprintf("昨天跌破布林通道下緣，今天重新站回，距中線還有 %s 的反彈空間，長期均線仍向上。", pct(room)),
			Metrics: []Metric{
				{Label: "通道下緣", Value: price(lo[t] / s.Factor[t])},
				{Label: "通道中線", Value: price(mid / s.Factor[t])},
				{Label: "反彈空間", Value: pct(room)},
			},
		}, true
	})
}

func (e *bollEval) exit(pos *Position, t int) (string, bool) {
	mid := e.mid[pos.Stock][t]
	if !math.IsNaN(mid) && e.pn.Stocks[pos.Stock].Adj[t] >= mid {
		return fmt.Sprintf("收盤回到 %.0f 日均線（通道中線），反彈達成。", e.p["days"]), true
	}
	return "", false
}
