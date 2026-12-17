
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func langArg(args []string) string {
	for i := 0; i+1 < len(args); i++ { if args[i] == "--lang" { return args[i+1] } }
	return "en"
}
func report(entries []Entry, lang string) {
	s := Analyze(entries)
	fmt.Printf("%s: %.0f%% · %s %.1f/10 · %s %.0f · %s %d · %s %d\n",
		L(lang, "adh"), s.Adherence, L(lang, "energy"), s.AvgEnergy,
		L(lang, "mobility"), s.TotalMobility, L(lang, "barriers"), s.TotalBarriers, L(lang, "wins"), s.TotalWins)
	for _, l := range Lines(s, lang) { fmt.Println("  " + l) }
}
func main() {
	args := os.Args[1:]; lang := langArg(args)
	if len(args) == 0 { fmt.Fprintln(os.Stderr, "usage: ara1172 demo|diary <file.json>|grafico [out.svg]|serve|--version [--lang en|pt|es]"); os.Exit(2) }
	switch args[0] {
	case "--version", "version": fmt.Println("ara1172 1.0.0")
	case "demo":
		fmt.Println("ARA 1172 — Physical Accessibility Diary (demo, 2026-12-17)")
		report(DemoEntries(), lang)
	case "diary":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "usage: ara1172 diary <file.json>"); os.Exit(2) }
		b, err := os.ReadFile(args[1]); if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		var entries []Entry
		if err := json.Unmarshal(b, &entries); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		report(entries, lang)
	case "grafico":
		if len(args) > 1 { os.WriteFile(args[1], []byte(GraficoSVG()), 0o644) } else { fmt.Print(GraficoSVG()) }
	case "serve": serve()
	default: fmt.Fprintln(os.Stderr, "unknown command"); os.Exit(2)
	}
}
