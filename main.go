package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var titles = map[string]string{"en": "ARA 1620 — Cell Biology Explorer (demo, 2026-12-18)", "pt": "ARA 1620 — Explorador de Biologia Celular (demo, 2026-12-18)", "es": "ARA 1620 — Explorador de Biología Celular (demo, 2026-12-18)"}
var labels = map[string]map[string]string{"en": {"m1": "Selected", "m2": "In catalog for this cell", "m3": "Energy organelles", "m4": "Membrane-bound", "nucleus": "Nucleus", "mitochondrion": "Mitochondrion", "ribosome": "Ribosome", "golgi": "Golgi apparatus", "lysosome": "Lysosome", "vacuole": "Vacuole", "chloroplast": "Chloroplast", "cell_wall": "Cell wall", "cytoskeleton": "Cytoskeleton", "endoplasmic_reticulum": "Endoplasmic reticulum", "nucleus_fn": "stores DNA and coordinates the cell", "mitochondrion_fn": "respiration: makes most ATP", "ribosome_fn": "builds proteins from mRNA", "golgi_fn": "modifies, sorts and ships proteins", "lysosome_fn": "digests worn-out material", "vacuole_fn": "stores water and solutes, turgor", "chloroplast_fn": "photosynthesis: light to sugars", "cell_wall_fn": "rigid support and protection", "cytoskeleton_fn": "shape, movement and transport tracks", "endoplasmic_reticulum_fn": "folds proteins and makes lipids"}, "pt": {"m1": "Selecionadas", "m2": "No catálogo desta célula", "m3": "Organelas de energia", "m4": "Com membrana", "nucleus": "Núcleo", "mitochondrion": "Mitocôndria", "ribosome": "Ribossomo", "golgi": "Complexo de Golgi", "lysosome": "Lisossomo", "vacuole": "Vacúolo", "chloroplast": "Cloroplasto", "cell_wall": "Parede celular", "cytoskeleton": "Citoesqueleto", "endoplasmic_reticulum": "Retículo endoplasmático", "nucleus_fn": "guarda o DNA e coordena a célula", "mitochondrion_fn": "respiração: produz a maior parte do ATP", "ribosome_fn": "monta proteínas a partir do mRNA", "golgi_fn": "modifica, separa e despacha proteínas", "lysosome_fn": "digere material desgastado", "vacuole_fn": "guarda água e solutos, turgescência", "chloroplast_fn": "fotossíntese: luz em açúcares", "cell_wall_fn": "suporte rígido e proteção", "cytoskeleton_fn": "forma, movimento e trilhos de transporte", "endoplasmic_reticulum_fn": "dobra proteínas e produz lipídios"}, "es": {"m1": "Seleccionados", "m2": "En el catálogo de esta célula", "m3": "Orgánulos de energía", "m4": "Con membrana", "nucleus": "Núcleo", "mitochondrion": "Mitocondria", "ribosome": "Ribosoma", "golgi": "Aparato de Golgi", "lysosome": "Lisosoma", "vacuole": "Vacuola", "chloroplast": "Cloroplasto", "cell_wall": "Pared celular", "cytoskeleton": "Citoesqueleto", "endoplasmic_reticulum": "Retículo endoplasmático", "nucleus_fn": "guarda el ADN y coordina la célula", "mitochondrion_fn": "respiración: produce la mayor parte del ATP", "ribosome_fn": "construye proteínas desde el ARNm", "golgi_fn": "modifica, clasifica y envía proteínas", "lysosome_fn": "digiere material desgastado", "vacuole_fn": "guarda agua y solutos, turgencia", "chloroplast_fn": "fotosíntesis: luz a azúcares", "cell_wall_fn": "soporte rígido y protección", "cytoskeleton_fn": "forma, movimiento y vías de transporte", "endoplasmic_reticulum_fn": "pliega proteínas y produce lípidos"}}

func printSummary(s Summary, lang string) {
	lab := labels[lang]
	if lab == nil {
		lab = labels["en"]
		lang = "en"
	}
	fmt.Println(titles[lang])
	for _, m := range s.Metrics {
		fmt.Printf("- %-28s %g %s\n", lab[m.ID], m.Value, m.Unit)
	}
	for _, r := range s.Rows {
		value := r.Value
		if r.ValueKey != "" {
			value = lab[r.ValueKey]
		}
		note := ""
		if r.NoteID != "" {
			note = " — " + lab[r.NoteID]
		}
		fmt.Printf("  %-28s %v %s%s\n", lab[r.ID], value, r.Unit, note)
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1620 1.0.0")
	case "demo":
		s, err := Analyze(DemoInput())
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "analyze", "analisar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1620 analyze exemplo/celula.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var inp Input
		if err := json.Unmarshal(raw, &inp); err != nil {
			fail(err)
		}
		s, err := Analyze(inp)
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		s, err := Analyze(DemoInput())
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(s)), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | analyze <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
