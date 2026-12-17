package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// ARA 1132 · Posture Diary — a local, private diary of posture evolution and
// symptoms. It only organizes records the user supplies; it is NOT a medical
// diagnosis or medical advice. Persistent/intense pain, tingling or weakness
// should be taken to a health professional.

const (
	AgentName = "ara1132"
	Port      = 11320
	Version   = "1.0.0"
	// HighDiscomfort is the threshold (0–10) counted as a "high" day.
	HighDiscomfort = 7.0
	// PersistentHighDays: high discomfort on at least this many distinct
	// days in one region raises the persistence signal.
	PersistentHighDays = 3
)

// Regions is the fixed set of body regions the diary tracks.
var Regions = []string{"neck", "shoulders", "upper_back", "lower_back", "hips", "knees", "wrists"}

// regionAliases accepts PT/ES spellings and maps them to the canonical key.
var regionAliases = map[string]string{
	"neck": "neck", "pescoco": "neck", "pescoço": "neck", "cuello": "neck",
	"shoulders": "shoulders", "ombros": "shoulders", "hombros": "shoulders",
	"upper_back": "upper_back", "costas_superiores": "upper_back", "espalda_alta": "upper_back",
	"lower_back": "lower_back", "lombar": "lower_back", "espalda_baja": "lower_back",
	"hips": "hips", "quadril": "hips", "caderas": "hips",
	"knees": "knees", "joelhos": "knees", "rodillas": "knees",
	"wrists": "wrists", "punhos": "wrists", "munecas": "wrists", "muñecas": "wrists",
}

// Record is one diary entry.
type Record struct {
	Date        string  `json:"date"`       // YYYY-MM-DD
	Region      string  `json:"region"`     // one of Regions (PT/ES aliases accepted)
	Discomfort  float64 `json:"discomfort"` // 0–10
	DurationMin int     `json:"duration_min"`
	Activity    string  `json:"activity"`
}

// RegionStat aggregates one body region.
type RegionStat struct {
	Region           string  `json:"region"`
	Count            int     `json:"count"`
	Mean             float64 `json:"mean"`
	Max              float64 `json:"max"`
	Trend            float64 `json:"trend"`     // mean(second half) − mean(first half), chronological
	Direction        string  `json:"direction"` // improving | stable | worsening
	HighDays         int     `json:"high_days"` // distinct days with discomfort >= 7
	TotalDurationMin int     `json:"total_duration_min"`
	Persistent       bool    `json:"persistent"`
	LastDate         string  `json:"last_date"`
}

// Summary is the full diary analysis.
type Summary struct {
	Count             int          `json:"count"`
	Days              int          `json:"days"`   // distinct days recorded
	Streak            int          `json:"streak"` // longest run of consecutive days
	PeriodStart       string       `json:"period_start"`
	PeriodEnd         string       `json:"period_end"`
	OverallMean       float64      `json:"overall_mean"`
	OverallMax        float64      `json:"overall_max"`
	MostAffected      string       `json:"most_affected"`
	Regions           []RegionStat `json:"regions"` // sorted by mean desc
	PersistentRegions []string     `json:"persistent_regions"`
	Signal            string       `json:"signal"` // seek_professional | monitor | keep_recording
	Records           []Record     `json:"records"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func normalize(r Record) (Record, error) {
	r.Date = strings.TrimSpace(r.Date)
	if _, err := time.Parse("2006-01-02", r.Date); err != nil {
		return r, fmt.Errorf("invalid date %q (want YYYY-MM-DD)", r.Date)
	}
	region, ok := regionAliases[strings.ToLower(strings.TrimSpace(r.Region))]
	if !ok {
		return r, fmt.Errorf("unknown region %q (want one of %s)", r.Region, strings.Join(Regions, ", "))
	}
	r.Region = region
	if r.Discomfort < 0 || r.Discomfort > 10 {
		return r, fmt.Errorf("discomfort %.1f out of range 0-10", r.Discomfort)
	}
	if r.DurationMin < 0 || r.DurationMin > 1440 {
		return r, fmt.Errorf("duration_min %d out of range 0-1440", r.DurationMin)
	}
	r.Activity = strings.TrimSpace(r.Activity)
	if r.Activity == "" {
		return r, fmt.Errorf("activity must not be empty")
	}
	return r, nil
}

// Analyze aggregates diary records per region and overall.
func Analyze(records []Record) (Summary, error) {
	if len(records) == 0 {
		return Summary{}, fmt.Errorf("no records")
	}
	norm := make([]Record, 0, len(records))
	for _, r := range records {
		n, err := normalize(r)
		if err != nil {
			return Summary{}, err
		}
		norm = append(norm, n)
	}
	sort.SliceStable(norm, func(i, j int) bool {
		if norm[i].Date != norm[j].Date {
			return norm[i].Date < norm[j].Date
		}
		return norm[i].Region < norm[j].Region
	})

	daySet := map[string]bool{}
	highDaySet := map[string]bool{} // any region, discomfort >= 7
	byRegion := map[string][]Record{}
	var sum, max float64
	for _, r := range norm {
		daySet[r.Date] = true
		if r.Discomfort >= HighDiscomfort {
			highDaySet[r.Date] = true
		}
		byRegion[r.Region] = append(byRegion[r.Region], r)
		sum += r.Discomfort
		if r.Discomfort > max {
			max = r.Discomfort
		}
	}

	stats := make([]RegionStat, 0, len(byRegion))
	persistent := []string{}
	for region, rs := range byRegion {
		st := RegionStat{Region: region, Count: len(rs), LastDate: rs[len(rs)-1].Date}
		high := map[string]bool{}
		var rsum float64
		for _, r := range rs {
			rsum += r.Discomfort
			if r.Discomfort > st.Max {
				st.Max = r.Discomfort
			}
			if r.Discomfort >= HighDiscomfort {
				high[r.Date] = true
			}
			st.TotalDurationMin += r.DurationMin
		}
		st.Mean = round2(rsum / float64(len(rs)))
		st.HighDays = len(high)
		st.Persistent = st.HighDays >= PersistentHighDays
		if st.Persistent {
			persistent = append(persistent, region)
		}
		// Trend: first half vs second half in chronological order.
		if len(rs) >= 2 {
			half := len(rs) / 2
			var first, second float64
			for _, r := range rs[:half] {
				first += r.Discomfort
			}
			for _, r := range rs[half:] {
				second += r.Discomfort
			}
			st.Trend = round2(second/float64(len(rs)-half) - first/float64(half))
		}
		switch {
		case st.Trend <= -0.5:
			st.Direction = "improving"
		case st.Trend >= 0.5:
			st.Direction = "worsening"
		default:
			st.Direction = "stable"
		}
		stats = append(stats, st)
	}
	sort.Slice(stats, func(i, j int) bool {
		if stats[i].Mean != stats[j].Mean {
			return stats[i].Mean > stats[j].Mean
		}
		if stats[i].Max != stats[j].Max {
			return stats[i].Max > stats[j].Max
		}
		return stats[i].Region < stats[j].Region
	})
	sort.Strings(persistent)

	// Longest consecutive-day streak.
	days := make([]string, 0, len(daySet))
	for d := range daySet {
		days = append(days, d)
	}
	sort.Strings(days)
	streak, run := 1, 1
	for i := 1; i < len(days); i++ {
		prev, _ := time.Parse("2006-01-02", days[i-1])
		cur, _ := time.Parse("2006-01-02", days[i])
		if cur.Sub(prev) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		if run > streak {
			streak = run
		}
	}

	signal := "keep_recording"
	switch {
	case len(persistent) > 0 || (max >= 9 && len(highDaySet) >= 2):
		signal = "seek_professional"
	case max >= HighDiscomfort:
		signal = "monitor"
	}

	return Summary{
		Count:             len(norm),
		Days:              len(days),
		Streak:            streak,
		PeriodStart:       days[0],
		PeriodEnd:         days[len(days)-1],
		OverallMean:       round2(sum / float64(len(norm))),
		OverallMax:        max,
		MostAffected:      stats[0].Region,
		Regions:           stats,
		PersistentRegions: persistent,
		Signal:            signal,
		Records:           norm,
	}, nil
}

// DemoRecords is the deterministic, fictional, offline demo diary.
// Reference date: 2026-12-17.
func DemoRecords() []Record {
	return []Record{
		{Date: "2026-12-04", Region: "lower_back", Discomfort: 7, DurationMin: 480, Activity: "desk work"},
		{Date: "2026-12-04", Region: "neck", Discomfort: 6, DurationMin: 300, Activity: "desk work"},
		{Date: "2026-12-05", Region: "shoulders", Discomfort: 4, DurationMin: 240, Activity: "desk work"},
		{Date: "2026-12-05", Region: "wrists", Discomfort: 3, DurationMin: 360, Activity: "typing"},
		{Date: "2026-12-06", Region: "lower_back", Discomfort: 8, DurationMin: 420, Activity: "long drive"},
		{Date: "2026-12-06", Region: "upper_back", Discomfort: 3, DurationMin: 180, Activity: "desk work"},
		{Date: "2026-12-07", Region: "neck", Discomfort: 5, DurationMin: 240, Activity: "reading in bed"},
		{Date: "2026-12-08", Region: "lower_back", Discomfort: 7, DurationMin: 480, Activity: "desk work"},
		{Date: "2026-12-08", Region: "hips", Discomfort: 2, DurationMin: 60, Activity: "walk"},
		{Date: "2026-12-09", Region: "shoulders", Discomfort: 5, DurationMin: 300, Activity: "desk work"},
		{Date: "2026-12-10", Region: "neck", Discomfort: 4, DurationMin: 200, Activity: "desk work"},
		{Date: "2026-12-10", Region: "knees", Discomfort: 2, DurationMin: 45, Activity: "running"},
		{Date: "2026-12-11", Region: "lower_back", Discomfort: 8, DurationMin: 500, Activity: "desk work"},
		{Date: "2026-12-12", Region: "shoulders", Discomfort: 6, DurationMin: 320, Activity: "carrying boxes"},
		{Date: "2026-12-12", Region: "wrists", Discomfort: 4, DurationMin: 400, Activity: "typing"},
		{Date: "2026-12-13", Region: "neck", Discomfort: 3, DurationMin: 180, Activity: "desk work"},
		{Date: "2026-12-13", Region: "upper_back", Discomfort: 4, DurationMin: 240, Activity: "gardening"},
		{Date: "2026-12-14", Region: "lower_back", Discomfort: 7, DurationMin: 460, Activity: "desk work"},
		{Date: "2026-12-15", Region: "hips", Discomfort: 3, DurationMin: 90, Activity: "cycling"},
		{Date: "2026-12-15", Region: "shoulders", Discomfort: 7, DurationMin: 360, Activity: "desk work"},
		{Date: "2026-12-16", Region: "neck", Discomfort: 3, DurationMin: 150, Activity: "desk work"},
		{Date: "2026-12-16", Region: "wrists", Discomfort: 3, DurationMin: 300, Activity: "typing"},
		{Date: "2026-12-17", Region: "knees", Discomfort: 2, DurationMin: 40, Activity: "running"},
		{Date: "2026-12-17", Region: "lower_back", Discomfort: 6, DurationMin: 420, Activity: "desk work"},
		{Date: "2026-12-17", Region: "shoulders", Discomfort: 7, DurationMin: 340, Activity: "desk work"},
	}
}
