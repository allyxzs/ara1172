
package main

import ("os"; "strings"; "testing")

func TestDemoSummary(t *testing.T) {
	s := Analyze(DemoEntries())
	if s.Days != 7 || s.TotalMobility != 224 || s.TotalBarriers != 16 || s.TotalWins != 19 { t.Fatalf("%+v", s) }
	if s.Adherence < 85 || s.Adherence > 86 { t.Fatalf("adherence %f", s.Adherence) }
	if s.EnergyTrend <= 0.3 || s.Streak != 6 { t.Fatalf("trend/streak %f %d", s.EnergyTrend, s.Streak) }
}
func TestEmpty(t *testing.T) { if Analyze(nil).Days != 0 { t.Fatal("empty") } }
func TestLinesTrilingual(t *testing.T) {
	s := Analyze(DemoEntries())
	if !strings.Contains(Lines(s, "pt")[0], "energia") { t.Fatal(Lines(s, "pt")) }
	if !strings.Contains(Lines(s, "es")[0], "energía") { t.Fatal(Lines(s, "es")) }
	if !strings.Contains(Lines(s, "en")[0], "Energy") { t.Fatal(Lines(s, "en")) }
}
func TestPageTrilingual(t *testing.T) {
	if !strings.Contains(paginaHTML, "localStorage.getItem('ara1172-lang')") { t.Fatal("localStorage") }
	for _, k := range []string{"run", "demo", "result", "waiting", "disclaimer", "privacy", "lang", "score", "title", "subtitle", "f_energy", "f_mobility_minutes", "f_barriers", "f_wins", "f_routine_done", "f_routine_total", "note"} {
		if strings.Count(paginaHTML, "\""+k+"\":") != 3 { t.Fatalf("key %s count %d", k, strings.Count(paginaHTML, "\""+k+"\":")) }
	}
}
func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f); if err != nil { t.Fatal(f) }
		if !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "assets/demo.gif") { t.Fatal(f) }
	}
}
func TestGraficoDeterministic(t *testing.T) { if GraficoSVG() != GraficoSVG() { t.Fatal("grafico") } }
