package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

type Metric struct {
	ID    string  `json:"id"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}
type Row struct {
	ID       string `json:"id"`
	Value    any    `json:"value"`
	Unit     string `json:"unit"`
	NoteID   string `json:"note_id,omitempty"`
	ValueKey string `json:"value_key,omitempty"`
}
type Point struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}
type Summary struct {
	Headline     float64
	HeadlineUnit string
	Metrics      []Metric
	Rows         []Row
	Series       []Point
	Extra        map[string]any
}

func (s Summary) MarshalJSON() ([]byte, error) {
	m := map[string]any{
		"headline": s.Headline, "headline_unit": s.HeadlineUnit,
		"metrics": s.Metrics, "rows": s.Rows, "series": s.Series,
	}
	for k, v := range s.Extra {
		m[k] = v
	}
	return json.Marshal(m)
}

func ChartSVG(s Summary) string {
	peak := 1.0
	for _, p := range s.Series {
		if math.Abs(p.Value) > peak {
			peak = math.Abs(p.Value)
		}
	}
	w, rowH, top := 760, 44, 64
	h := top + rowH*len(s.Series) + 24
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %d %d\" width=\"%d\" height=\"%d\">\n", w, h, w, h)
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" rx=\"18\" fill=\"#0b1420\"/>\n", w, h)
	fmt.Fprintf(&b, "<text x=\"28\" y=\"38\" font-family=\"sans-serif\" font-size=\"20\" font-weight=\"bold\" fill=\"#e8f6ff\">Cell Biology Explorer</text>\n")
	for i, p := range s.Series {
		y := top + i*rowH
		bw := math.Max(2, 430*math.Abs(p.Value)/peak)
		fmt.Fprintf(&b, "<text x=\"28\" y=\"%d\" font-family=\"sans-serif\" font-size=\"14\" fill=\"#a9c3d9\">%s</text>\n", y+20, p.Label)
		fmt.Fprintf(&b, "<rect x=\"210\" y=\"%d\" width=\"%.1f\" height=\"24\" rx=\"12\" fill=\"#e879f9\"/>\n", y, bw)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%d\" font-family=\"sans-serif\" font-size=\"14\" fill=\"#e8f6ff\">%g</text>\n", 222+bw, y+18, p.Value)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
