
package main

import (
	"fmt"
	"math"
	"sort"
)

// Diary of routine / evolution. Pure core, testable.
type Entry struct {
	Date            string `json:"date"`
	Energy          float64 `json:"energy"`
	MobilityMinutes float64 `json:"mobility_minutes"`
	Barriers        int    `json:"barriers"`
	Wins            int    `json:"wins"`
	RoutineDone     int    `json:"routine_done"`
	RoutineTotal    int    `json:"routine_total"`
}
type Summary struct {
	Days int; Adherence float64; AvgEnergy float64; EnergyTrend float64
	TotalMobility float64; TotalBarriers int; TotalWins int; Streak int; BestDay string
}

func DemoEntries() []Entry {
	return []Entry{
		{"2026-12-11", 5, 20, 4, 1, 3, 5}, {"2026-12-12", 6, 25, 3, 2, 4, 5},
		{"2026-12-13", 6, 30, 3, 2, 4, 5}, {"2026-12-14", 7, 32, 2, 3, 5, 5},
		{"2026-12-15", 7, 35, 2, 3, 4, 5}, {"2026-12-16", 8, 40, 1, 4, 5, 5},
		{"2026-12-17", 8, 42, 1, 4, 5, 5},
	}
}
func Analyze(entries []Entry) Summary {
	es := append([]Entry(nil), entries...)
	sort.Slice(es, func(i, j int) bool { return es[i].Date < es[j].Date })
	s := Summary{Days: len(es)}
	if len(es) == 0 { return s }
	var done, total int; var energy float64; best := -1.0
	for _, e := range es {
		done += e.RoutineDone; total += e.RoutineTotal; energy += e.Energy
		s.TotalMobility += e.MobilityMinutes; s.TotalBarriers += e.Barriers; s.TotalWins += e.Wins
		if e.Energy > best { best = e.Energy; s.BestDay = e.Date }
	}
	if total > 0 { s.Adherence = 100 * float64(done) / float64(total) }
	s.AvgEnergy = energy / float64(len(es))
	half := len(es) / 2
	if half > 0 {
		var a, b float64
		for _, e := range es[:half] { a += e.Energy }
		for _, e := range es[half:] { b += e.Energy }
		s.EnergyTrend = b/float64(len(es)-half) - a/float64(half)
	}
	for i := len(es) - 1; i >= 0; i-- {
		e := es[i]
		if e.RoutineTotal > 0 && float64(e.RoutineDone)/float64(e.RoutineTotal) >= 0.7 { s.Streak++ } else { break }
	}
	return s
}
func round1(v float64) float64 { return math.Round(v*10) / 10 }

var labels = map[string]map[string]string{
	"en": {"adh": "Routine adherence", "energy": "Avg energy", "mobility": "Movement (min)", "barriers": "Barriers", "wins": "Wins", "streak": "Day streak ≥70%",
		"head": "Your week at a glance", "trend_up": "Energy is trending up (+%.1f) — the routine is paying off.",
		"trend_down": "Energy is trending down (%.1f) — consider lighter days and rest.", "trend_flat": "Energy is steady (%.1f).",
		"best": "Best-energy day: %s.", "barrier_line": "%d barriers met, %d wins celebrated — wins are outpacing barriers: %v."},
	"pt": {"adh": "Adesão à rotina", "energy": "Energia média", "mobility": "Movimento (min)", "barriers": "Barreiras", "wins": "Conquistas", "streak": "Sequência ≥70%",
		"head": "Sua semana num relance", "trend_up": "A energia está subindo (+%.1f) — a rotina está valendo a pena.",
		"trend_down": "A energia está caindo (%.1f) — considere dias mais leves e descanso.", "trend_flat": "Energia estável (%.1f).",
		"best": "Dia de maior energia: %s.", "barrier_line": "%d barreiras encontradas, %d conquistas celebradas — conquistas superando barreiras: %v."},
	"es": {"adh": "Adherencia a la rutina", "energy": "Energía media", "mobility": "Movimiento (min)", "barriers": "Barreras", "wins": "Logros", "streak": "Racha ≥70%",
		"head": "Tu semana de un vistazo", "trend_up": "La energía va en aumento (+%.1f): la rutina está dando frutos.",
		"trend_down": "La energía va bajando (%.1f): considera días más ligeros y descanso.", "trend_flat": "Energía estable (%.1f).",
		"best": "Día de mayor energía: %s.", "barrier_line": "%d barreras encontradas, %d logros celebrados — logros superando barreras: %v."},
}
func L(lang, key string) string { if m, ok := labels[lang]; ok { return m[key] }; return labels["en"][key] }
func Lines(s Summary, lang string) []string {
	trend := L(lang, "trend_flat")
	if s.EnergyTrend > 0.3 { trend = L(lang, "trend_up") } else if s.EnergyTrend < -0.3 { trend = L(lang, "trend_down") }
	return []string{
		fmt.Sprintf(trend, round1(s.EnergyTrend)),
		fmt.Sprintf(L(lang, "best"), s.BestDay),
		fmt.Sprintf(L(lang, "barrier_line"), s.TotalBarriers, s.TotalWins, s.TotalWins > s.TotalBarriers),
	}
}
