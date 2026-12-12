package context

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"sort"

	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

const (
	bucketMarketDays = "market_days"
	bucketSettings   = "settings"
	bucketHoldings   = "holdings"

	settingsKey = "app"
)

// SaveMarketDay stores one market day, gzipped: a day of the whole market is
// about 200 KB of JSON and the history holds hundreds of them.
func (d *dbContext) SaveMarketDay(day *model.MarketDay) error {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if err := json.NewEncoder(zw).Encode(day); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return d.db.Put(bucketMarketDays, day.Date, buf.Bytes())
}

// StoredMarketDates lists every stored date, trading or not.
func (d *dbContext) StoredMarketDates() (map[string]bool, error) {
	dates := map[string]bool{}
	err := d.db.ForEach(bucketMarketDays, func(key string, _ []byte) error {
		dates[key] = true
		return nil
	})
	return dates, err
}

// LoadMarketDays returns the stored trading days, oldest first.
func (d *dbContext) LoadMarketDays() ([]*model.MarketDay, error) {
	days := []*model.MarketDay{}
	err := d.db.ForEach(bucketMarketDays, func(key string, value []byte) error {
		zr, err := gzip.NewReader(bytes.NewReader(value))
		if err != nil {
			return fmt.Errorf("market day %s: %w", key, err)
		}
		raw, err := io.ReadAll(zr)
		if err != nil {
			return fmt.Errorf("market day %s: %w", key, err)
		}
		var day model.MarketDay
		if err := json.Unmarshal(raw, &day); err != nil {
			return fmt.Errorf("market day %s: %w", key, err)
		}
		if day.Trading {
			days = append(days, &day)
		}
		return nil
	})
	sort.Slice(days, func(i, j int) bool { return days[i].Date < days[j].Date })
	return days, err
}

// GetSettings returns nil when nothing has been saved yet.
func (d *dbContext) GetSettings() (*model.Settings, error) {
	raw, err := d.db.Get(bucketSettings, settingsKey)
	if err != nil || raw == nil {
		return nil, err
	}
	var s model.Settings
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func (d *dbContext) SaveSettings(s *model.Settings) error {
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return d.db.Put(bucketSettings, settingsKey, raw)
}

// ListHoldings returns holdings, oldest entry first.
func (d *dbContext) ListHoldings() ([]model.Holding, error) {
	out := []model.Holding{}
	err := d.db.ForEach(bucketHoldings, func(_ string, value []byte) error {
		var h model.Holding
		if err := json.Unmarshal(value, &h); err != nil {
			return err
		}
		out = append(out, h)
		return nil
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].EntryDate != out[j].EntryDate {
			return out[i].EntryDate < out[j].EntryDate
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, err
}

func (d *dbContext) GetHolding(id string) (*model.Holding, error) {
	raw, err := d.db.Get(bucketHoldings, id)
	if err != nil || raw == nil {
		return nil, err
	}
	var h model.Holding
	if err := json.Unmarshal(raw, &h); err != nil {
		return nil, err
	}
	return &h, nil
}

func (d *dbContext) SaveHolding(h *model.Holding) error {
	raw, err := json.Marshal(h)
	if err != nil {
		return err
	}
	return d.db.Put(bucketHoldings, h.ID, raw)
}

func (d *dbContext) DeleteHolding(id string) error {
	return d.db.Delete(bucketHoldings, id)
}
