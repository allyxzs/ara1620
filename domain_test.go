package main

import (
	"strings"
	"testing"
)

func TestDemoPlantCell(t *testing.T) {
	s, err := Analyze(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if s.Headline != 6 || s.Extra["available"] != 10 {
		t.Fatalf("headline/available: %v %v", s.Headline, s.Extra["available"])
	}
	if s.Extra["energy"] != 2 || s.Extra["membrane_bound"] != 4 {
		t.Fatalf("energy/membrane: %v %v", s.Extra["energy"], s.Extra["membrane_bound"])
	}
}

func TestAnimalCatalog(t *testing.T) {
	s, err := Analyze(Input{CellType: "animal", Selected: []string{"nucleus", "lysosome"}})
	if err != nil {
		t.Fatal(err)
	}
	if s.Extra["available"] != 8 || s.Headline != 2 {
		t.Fatalf("animal: %v %v", s.Extra["available"], s.Headline)
	}
}

func TestChloroplastRejectedInAnimal(t *testing.T) {
	if _, err := Analyze(Input{CellType: "animal", Selected: []string{"chloroplast"}}); err == nil {
		t.Fatal("chloroplast in animal cell must fail")
	}
	if _, err := Analyze(Input{CellType: "animal", Selected: []string{"cell_wall"}}); err == nil {
		t.Fatal("cell wall in animal cell must fail")
	}
}

func TestDuplicatesDedupedAndSortedBySize(t *testing.T) {
	s, err := Analyze(Input{CellType: "plant", Selected: []string{"ribosome", "vacuole", "ribosome"}})
	if err != nil {
		t.Fatal(err)
	}
	if s.Headline != 2 || s.Rows[0].ID != "vacuole" {
		t.Fatalf("dedupe/sort: %v %v", s.Headline, s.Rows[0].ID)
	}
}

func TestErrors(t *testing.T) {
	for _, inp := range []Input{
		{CellType: "fungus", Selected: []string{"nucleus"}},
		{CellType: "plant", Selected: nil},
		{CellType: "plant", Selected: []string{"plasmid"}},
	} {
		if _, err := Analyze(inp); err == nil {
			t.Fatalf("expected error for %+v", inp)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	s, _ := Analyze(DemoInput())
	if ChartSVG(s) != ChartSVG(s) || !strings.Contains(ChartSVG(s), "vacuole") {
		t.Fatal("chart must be deterministic and list organelles")
	}
}
