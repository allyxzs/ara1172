
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const porta = 11720

type metric struct { Label string `json:"label"`; Value string `json:"value"` }
type result struct {
	Score int `json:"score"`; Headline string `json:"headline"`
	Metrics []metric `json:"metrics"`; Lines []string `json:"lines"`
}
func makeResult(entries []Entry, lang string) result {
	s := Analyze(entries)
	return result{Score: int(s.Adherence + 0.5), Headline: L(lang, "head"),
		Metrics: []metric{
			{L(lang, "adh"), fmt.Sprintf("%.0f%%", s.Adherence)},
			{L(lang, "energy"), fmt.Sprintf("%.1f/10", s.AvgEnergy)},
			{L(lang, "mobility"), fmt.Sprintf("%.0f", s.TotalMobility)},
			{L(lang, "barriers"), fmt.Sprint(s.TotalBarriers)},
			{L(lang, "wins"), fmt.Sprint(s.TotalWins)},
			{L(lang, "streak"), fmt.Sprint(s.Streak)},
		}, Lines: Lines(s, lang)}
}
func langOf(r *http.Request) string {
	l := r.URL.Query().Get("lang")
	if l == "pt" || l == "es" { return l }
	return "en"
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "agente": "ara1172", "porta": porta}) })
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, makeResult(DemoEntries(), langOf(r))) })
	mux.HandleFunc("/api/diary", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "POST only", 405); return }
		var today Entry
		if err := json.NewDecoder(r.Body).Decode(&today); err != nil { http.Error(w, err.Error(), 400); return }
		today.Date = time.Now().Format("2006-01-02")
		entries := append(DemoEntries(), today)
		writeJSON(w, makeResult(entries, langOf(r))) })
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML) })
	return mux
}
func serve() {
	fmt.Printf("ARA 1172 on http://127.0.0.1:%d\n", porta)
	http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), handler())
}
