package main

import (
	"fmt"
	"sort"
)

type Input struct {
	CellType string   `json:"cell_type"`
	Selected []string `json:"selected"`
}

type organelle struct {
	ID       string
	Animal   bool
	Plant    bool
	Membrane bool
	Energy   bool
	Size     float64 // illustrative relative size, %
}

var catalog = []organelle{
	{"nucleus", true, true, true, false, 18},
	{"mitochondrion", true, true, true, true, 12},
	{"ribosome", true, true, false, false, 3},
	{"golgi", true, true, true, false, 8},
	{"lysosome", true, true, true, false, 5},
	{"vacuole", true, true, true, false, 22},
	{"chloroplast", false, true, true, true, 16},
	{"cell_wall", false, true, false, false, 10},
	{"cytoskeleton", true, true, false, false, 9},
	{"endoplasmic_reticulum", true, true, true, false, 14},
}

func DemoInput() Input {
	return Input{CellType: "plant",
		Selected: []string{"nucleus", "mitochondrion", "chloroplast", "vacuole", "cell_wall", "ribosome"}}
}

func Analyze(inp Input) (Summary, error) {
	if inp.CellType != "animal" && inp.CellType != "plant" {
		return Summary{}, fmt.Errorf("cell_type must be animal or plant")
	}
	if len(inp.Selected) == 0 {
		return Summary{}, fmt.Errorf("selected must list at least one organelle")
	}
	byID := map[string]organelle{}
	available := 0
	for _, o := range catalog {
		byID[o.ID] = o
		if (inp.CellType == "animal" && o.Animal) || (inp.CellType == "plant" && o.Plant) {
			available++
		}
	}
	seen := map[string]bool{}
	var chosen []organelle
	for _, id := range inp.Selected {
		o, ok := byID[id]
		if !ok {
			return Summary{}, fmt.Errorf("unknown organelle %q", id)
		}
		if inp.CellType == "animal" && !o.Animal {
			return Summary{}, fmt.Errorf("%s does not occur in animal cells", id)
		}
		if inp.CellType == "plant" && !o.Plant {
			return Summary{}, fmt.Errorf("%s does not occur in plant cells", id)
		}
		if !seen[id] {
			seen[id] = true
			chosen = append(chosen, o)
		}
	}
	sort.Slice(chosen, func(i, j int) bool { return chosen[i].Size > chosen[j].Size })
	energy, membrane := 0, 0
	s := Summary{Headline: float64(len(chosen)), HeadlineUnit: "",
		Extra: map[string]any{"cell_type": inp.CellType, "available": available}}
	for _, o := range chosen {
		if o.Energy {
			energy++
		}
		if o.Membrane {
			membrane++
		}
		s.Rows = append(s.Rows, Row{ID: o.ID, Value: o.Size, Unit: "%", NoteID: o.ID + "_fn"})
		s.Series = append(s.Series, Point{Label: o.ID, Value: o.Size})
	}
	s.Metrics = []Metric{
		{ID: "m1", Value: float64(len(chosen)), Unit: ""},
		{ID: "m2", Value: float64(available), Unit: ""},
		{ID: "m3", Value: float64(energy), Unit: ""},
		{ID: "m4", Value: float64(membrane), Unit: ""},
	}
	s.Extra["selected"] = len(chosen)
	s.Extra["energy"] = energy
	s.Extra["membrane_bound"] = membrane
	return s, nil
}
