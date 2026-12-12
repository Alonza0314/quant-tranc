package market

import "time"

// Taipei is the exchange's time zone. Taiwan keeps UTC+8 all year, so a fixed
// zone avoids needing tzdata in the image.
var Taipei = time.FixedZone("Asia/Taipei", 8*60*60)

const (
	sessionOpenMinute  = 9 * 60     // 09:00
	sessionCloseMinute = 13*60 + 35 // 13:30 close, plus a few minutes for the closing print
)

// SessionOpen reports whether the TWSE regular session is running at t.
// Exchange holidays are not known here and count as open on weekdays.
func SessionOpen(t time.Time) bool {
	local := t.In(Taipei)
	if local.Weekday() == time.Saturday || local.Weekday() == time.Sunday {
		return false
	}
	minute := local.Hour()*60 + local.Minute()
	return minute >= sessionOpenMinute && minute < sessionCloseMinute
}
