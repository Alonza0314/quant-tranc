package quant

import "math"

// All indicators take a series that may start with NaN (before listing) and
// return NaN until they have enough values.

func sma(x []float64, n int) []float64 {
	out := nanSlice(len(x))
	sum, count := 0.0, 0
	for i, v := range x {
		if math.IsNaN(v) {
			sum, count = 0, 0
			continue
		}
		sum += v
		count++
		if count > n {
			sum -= x[i-n]
			count = n
		}
		if count == n {
			out[i] = sum / float64(n)
		}
	}
	return out
}

// rollingMax of the n values before i (not including i).
func priorMax(x []float64, n int) []float64 {
	out := nanSlice(len(x))
	for i := n; i < len(x); i++ {
		m := math.Inf(-1)
		for j := i - n; j < i; j++ {
			if math.IsNaN(x[j]) {
				m = nan
				break
			}
			m = math.Max(m, x[j])
		}
		out[i] = m
	}
	return out
}

func priorMin(x []float64, n int) []float64 {
	neg := make([]float64, len(x))
	for i, v := range x {
		neg[i] = -v
	}
	out := priorMax(neg, n)
	for i := range out {
		out[i] = -out[i]
	}
	return out
}

// rsi is Wilder's relative strength index.
func rsi(x []float64, n int) []float64 {
	out := nanSlice(len(x))
	gain, loss := 0.0, 0.0
	count := 0
	for i := 1; i < len(x); i++ {
		if math.IsNaN(x[i]) || math.IsNaN(x[i-1]) {
			gain, loss, count = 0, 0, 0
			continue
		}
		d := x[i] - x[i-1]
		up, down := math.Max(d, 0), math.Max(-d, 0)
		count++
		if count <= n {
			gain += up / float64(n)
			loss += down / float64(n)
		} else {
			gain = (gain*float64(n-1) + up) / float64(n)
			loss = (loss*float64(n-1) + down) / float64(n)
		}
		if count >= n {
			if loss == 0 {
				out[i] = 100
			} else {
				out[i] = 100 - 100/(1+gain/loss)
			}
		}
	}
	return out
}

// rollingStd of daily returns over n days ending at i.
func returnStd(x []float64, n int) []float64 {
	out := nanSlice(len(x))
	for i := n; i < len(x); i++ {
		sum, sq := 0.0, 0.0
		ok := true
		for j := i - n + 1; j <= i; j++ {
			if math.IsNaN(x[j]) || math.IsNaN(x[j-1]) || x[j-1] == 0 {
				ok = false
				break
			}
			r := x[j]/x[j-1] - 1
			sum += r
			sq += r * r
		}
		if !ok {
			continue
		}
		mean := sum / float64(n)
		out[i] = math.Sqrt(math.Max(sq/float64(n)-mean*mean, 0))
	}
	return out
}

func stddev(x []float64, n int) []float64 {
	out := nanSlice(len(x))
	mean := sma(x, n)
	for i := n - 1; i < len(x); i++ {
		if math.IsNaN(mean[i]) {
			continue
		}
		sq := 0.0
		for j := i - n + 1; j <= i; j++ {
			sq += (x[j] - mean[i]) * (x[j] - mean[i])
		}
		out[i] = math.Sqrt(sq / float64(n))
	}
	return out
}

// avgOver is the mean of the n values ending at i, ignoring NaN; NaN if fewer than n/2 values.
func avgOver(x []float64, i, n int) float64 {
	sum, count := 0.0, 0
	for j := max(i-n+1, 0); j <= i; j++ {
		if !math.IsNaN(x[j]) {
			sum += x[j]
			count++
		}
	}
	if count < n/2 || count == 0 {
		return nan
	}
	return sum / float64(count)
}
