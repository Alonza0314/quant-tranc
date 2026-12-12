package quant

import "math"

// Taiwan stock trading costs: brokerage fee on both sides (often discounted,
// minimum NT$20 for board lots, NT$1 for odd lots), securities transaction
// tax on sells.
const (
	FeeRate      = 0.001425
	TaxRate      = 0.003
	minFeeLot    = 20.0
	minFeeOddLot = 1.0
	LotShares    = 1000.0
)

func fee(value float64, oddLot bool) float64 {
	minFee := minFeeLot
	if oddLot {
		minFee = minFeeOddLot
	}
	return math.Max(math.Round(value*FeeRate), minFee)
}

// sharesFor is how many shares money buys at price, in board lots unless oddLot.
func sharesFor(money, price float64, oddLot bool) float64 {
	if price <= 0 || money <= 0 {
		return 0
	}
	shares := math.Floor(money / (price * (1 + FeeRate)))
	if !oddLot {
		shares = math.Floor(shares/LotShares) * LotShares
	}
	return shares
}

// SharesFor is sharesFor for callers outside the package.
func SharesFor(money, price float64, oddLot bool) int64 {
	return int64(sharesFor(money, price, oddLot))
}
