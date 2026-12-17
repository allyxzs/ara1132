package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders mean discomfort per region (bars, 0–10) with a max marker
// and the "high" threshold line. Deterministic byte-for-byte.
func ChartSVG(records []Record) string {
	s, err := Analyze(records)
	if err != nil {
		return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 120"><rect width="880" height="120" fill="#160a2e"/><text x="40" y="68" font-family="monospace" font-size="20" fill="#f3e8ff">no data</text></svg>` + "\n"
	}
	labels := map[string]string{
		"neck": "Neck", "shoulders": "Shoulders", "upper_back": "Upper back",
		"lower_back": "Lower back", "hips": "Hips", "knees": "Knees", "wrists": "Wrists",
	}
	heat := func(v float64) string {
		switch {
		case v >= 7:
			return "#f43f5e"
		case v >= 5:
			return "#e879f9"
		case v >= 3.5:
			return "#a78bfa"
		default:
			return "#7c5cd6"
		}
	}
	height := 120 + len(s.Regions)*56
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 %d" role="img" aria-label="Mean discomfort by body region">`+"\n", height))
	b.WriteString(fmt.Sprintf(`<rect width="880" height="%d" fill="#160a2e"/><text x="40" y="48" font-family="monospace" font-size="24" font-weight="700" fill="#f3e8ff">ARA 1132 — Mean discomfort by region (0–10)</text>`+"\n", height))
	b.WriteString(`<text x="40" y="76" font-family="monospace" font-size="14" fill="#c4b5fd">bar = mean · ◆ = max · dashed line = high threshold 7 · demo data, reference 2026-12-17</text>` + "\n")
	// scale 0..10 -> x 220..780
	thX := 220 + HighDiscomfort/10*560
	b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="92" x2="%.1f" y2="%d" stroke="#f43f5e" stroke-dasharray="5 5" opacity="0.7"/>`+"\n", thX, thX, height-24))
	for i, r := range s.Regions {
		y := 104 + i*56
		w := r.Mean / 10 * 560
		maxX := 220 + r.Max/10*560
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#e9d5ff">%s</text>`, y+24, labels[r.Region]))
		b.WriteString(fmt.Sprintf(`<rect x="220" y="%d" width="560" height="34" rx="10" fill="#ffffff" opacity="0.07"/>`, y))
		b.WriteString(fmt.Sprintf(`<rect x="220" y="%d" width="%.1f" height="34" rx="10" fill="%s"/>`, y, w, heat(r.Mean)))
		b.WriteString(fmt.Sprintf(`<path d="M %.1f %d l 9 9 l -9 9 l -9 -9 Z" fill="#ffffff"/>`, maxX, y+8))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%.2f</text>`+"\n", 232+w, y+24, r.Mean))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
