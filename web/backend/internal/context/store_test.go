package context

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Alonza0314/quant-tranc/web/backend/logger"
	"github.com/Alonza0314/quant-tranc/web/backend/model"
)

func newTestDb(t *testing.T) *dbContext {
	t.Helper()
	d, err := newDbContext(&dbContextIE{
		dbType:        "bbolt",
		dbPath:        filepath.Join(t.TempDir(), "test.db"),
		BackendLogger: logger.NewBackendLogger("error", "", true),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.release)
	return d
}

func f(v float64) *float64 { return &v }

func TestMarketDaysRoundTrip(t *testing.T) {
	d := newTestDb(t)
	days := []*model.MarketDay{
		{Date: "2026-12-08", Trading: true, Taiex: f(38976.81), Rows: []model.DayRow{
			{Code: "2330", Name: "台積電", Market: "tse", Open: f(2125), High: f(2150), Low: f(2105), Close: 2130, Ref: f(2140), Volume: 39129, Turnover: 8.3e10, PE: f(21.68), Yield: f(1.03), PB: f(7.89)},
		}},
		{Date: "2026-12-06", Trading: false},
		{Date: "2026-12-07", Trading: true, Rows: []model.DayRow{{Code: "0050", Name: "元大台灣50", Market: "tse", Close: 91.65}}},
	}
	for _, day := range days {
		if err := d.SaveMarketDay(day); err != nil {
			t.Fatal(err)
		}
	}

	stored, err := d.StoredMarketDates()
	if err != nil || len(stored) != 3 {
		t.Fatalf("stored dates %v, %v", stored, err)
	}
	loaded, err := d.LoadMarketDays()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 2 || loaded[0].Date != "2026-12-07" || loaded[1].Date != "2026-12-08" {
		t.Fatalf("want the two trading days in order, got %+v", loaded)
	}
	r := loaded[1].Rows[0]
	if r.Code != "2330" || r.Close != 2130 || *r.Ref != 2140 || *r.PB != 7.89 || r.Open == nil || loaded[0].Rows[0].PE != nil {
		t.Fatalf("row did not round-trip: %+v", r)
	}
}

func TestSettingsAndHoldings(t *testing.T) {
	d := newTestDb(t)
	if s, err := d.GetSettings(); err != nil || s != nil {
		t.Fatalf("expected no settings yet, got %v, %v", s, err)
	}
	want := &model.Settings{Capital: 1e6, OddLot: true, Plans: []model.Plan{{StrategyID: "vam", AllocationPct: 50, MaxPositions: 5, Params: map[string]float64{"top": 10}}}}
	if err := d.SaveSettings(want); err != nil {
		t.Fatal(err)
	}
	got, err := d.GetSettings()
	if err != nil || got.Capital != 1e6 || got.Plans[0].Params["top"] != 10 {
		t.Fatalf("settings did not round-trip: %+v, %v", got, err)
	}

	now := time.Now()
	for _, h := range []model.Holding{
		{ID: "b", Code: "2330", EntryDate: "2026-12-08", CreatedAt: now},
		{ID: "a", Code: "1101", EntryDate: "2026-12-01", CreatedAt: now},
	} {
		if err := d.SaveHolding(&h); err != nil {
			t.Fatal(err)
		}
	}
	list, _ := d.ListHoldings()
	if len(list) != 2 || list[0].Code != "1101" {
		t.Fatalf("holdings should come oldest first: %+v", list)
	}
	if err := d.DeleteHolding("a"); err != nil {
		t.Fatal(err)
	}
	if h, _ := d.GetHolding("a"); h != nil {
		t.Fatal("holding a should be gone")
	}
}
