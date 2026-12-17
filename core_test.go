package main

import (
	"os"
	"strings"
	"testing"
)

func TestAnalyzeDemo(t *testing.T) {
	s, err := Analyze(DemoRecords())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 25 || s.Days != 14 || s.Streak != 14 {
		t.Fatalf("count/days/streak: %+v", s)
	}
	if s.PeriodStart != "2026-12-04" || s.PeriodEnd != "2026-12-17" {
		t.Fatalf("period: %s..%s", s.PeriodStart, s.PeriodEnd)
	}
	if s.MostAffected != "lower_back" || s.OverallMean != 4.76 || s.OverallMax != 8 {
		t.Fatalf("most/mean/max: %s %.2f %.1f", s.MostAffected, s.OverallMean, s.OverallMax)
	}
	if len(s.Regions) != 7 || s.Regions[0].Region != "lower_back" {
		t.Fatalf("regions: %+v", s.Regions)
	}
	lb := s.Regions[0]
	if lb.Mean != 7.17 || lb.Max != 8 || lb.HighDays != 5 || !lb.Persistent {
		t.Fatalf("lower_back: %+v", lb)
	}
	if len(s.PersistentRegions) != 1 || s.PersistentRegions[0] != "lower_back" {
		t.Fatalf("persistent: %v", s.PersistentRegions)
	}
	if s.Signal != "seek_professional" {
		t.Fatalf("signal: %s", s.Signal)
	}
	byRegion := map[string]RegionStat{}
	for _, r := range s.Regions {
		byRegion[r.Region] = r
	}
	if byRegion["neck"].Direction != "improving" || byRegion["neck"].Trend >= -0.5 {
		t.Fatalf("neck should improve: %+v", byRegion["neck"])
	}
	if byRegion["shoulders"].Direction != "worsening" || byRegion["shoulders"].Trend < 0.5 {
		t.Fatalf("shoulders should worsen: %+v", byRegion["shoulders"])
	}
	if byRegion["shoulders"].Persistent {
		t.Fatal("shoulders has only 2 high days, must not be persistent")
	}
}

func TestAnalyzeSignals(t *testing.T) {
	calm, err := Analyze([]Record{
		{Date: "2026-12-01", Region: "neck", Discomfort: 2, DurationMin: 60, Activity: "desk"},
		{Date: "2026-12-03", Region: "neck", Discomfort: 3, DurationMin: 60, Activity: "desk"},
	})
	if err != nil || calm.Signal != "keep_recording" || calm.Streak != 1 || calm.Days != 2 {
		t.Fatalf("calm: %+v %v", calm, err)
	}
	high, err := Analyze([]Record{
		{Date: "2026-12-01", Region: "lombar", Discomfort: 8, DurationMin: 60, Activity: "desk"},
	})
	if err != nil || high.Signal != "monitor" || high.MostAffected != "lower_back" {
		t.Fatalf("alias+monitor: %+v %v", high, err)
	}
	severe, err := Analyze([]Record{
		{Date: "2026-12-01", Region: "cuello", Discomfort: 9, DurationMin: 60, Activity: "desk"},
		{Date: "2026-12-02", Region: "neck", Discomfort: 7, DurationMin: 60, Activity: "desk"},
	})
	if err != nil || severe.Signal != "seek_professional" {
		t.Fatalf("severe: %+v %v", severe, err)
	}
}

func TestAnalyzeErrors(t *testing.T) {
	bad := [][]Record{
		nil,
		{{Date: "17/12/2026", Region: "neck", Discomfort: 3, Activity: "x"}},
		{{Date: "2026-12-17", Region: "elbow", Discomfort: 3, Activity: "x"}},
		{{Date: "2026-12-17", Region: "neck", Discomfort: 11, Activity: "x"}},
		{{Date: "2026-12-17", Region: "neck", Discomfort: -1, Activity: "x"}},
		{{Date: "2026-12-17", Region: "neck", Discomfort: 3, DurationMin: 2000, Activity: "x"}},
		{{Date: "2026-12-17", Region: "neck", Discomfort: 3, Activity: "  "}},
	}
	for i, recs := range bad {
		if _, err := Analyze(recs); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoRecords()), ChartSVG(DemoRecords())
	if a != b || !strings.Contains(a, "Lower back") || !strings.Contains(a, "7.17") {
		t.Fatal("chart not deterministic or missing demo values")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1132-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "documentElement.lang"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// Same key set in the three dictionaries: each key appears exactly
	// 3 times as a dictionary entry ("{key:\"" or ",key:\"").
	keys := []string{"title", "subtitle", "limits", "bodymap", "clickhint", "legendlo", "legendhi",
		"days", "streak", "most", "overallmean", "entries", "period",
		"signal_seek_professional", "signal_monitor", "signal_keep_recording",
		"addtitle", "fdate", "fregion", "fdiscomfort", "fduration", "factivity", "factivityph",
		"addbtn", "resetbtn", "regionstitle", "rmean", "rmax", "rtrend", "rentries", "rhighdays",
		"persistent", "improving", "stable", "worsening", "minutes", "ok", "err", "privacy",
		"neck", "shoulders", "upper_back", "lower_back", "hips", "knees", "wrists"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
	// Health disclaimer must be present in all three languages.
	for _, needle := range []string{"not a diagnosis", "não é diagnóstico", "no es un diagnóstico",
		"health professional", "profissional de saúde", "profesional de salud"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing health limit %q", needle)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md",
			"assets/demo.gif", "assets/print.png", "assets/grafico.svg", "assets/logo.svg"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
