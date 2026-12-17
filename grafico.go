
package main

import "fmt"

func GraficoSVG() string {
	es := DemoEntries(); bars := ""
	for i, e := range es {
		x := 60 + i*92; h := e.MobilityMinutes * 4.2
		bars += fmt.Sprintf("<rect x='%d' y='%.0f' width='54' height='%.0f' rx='10' fill='#e879f9'/>"+
			"<text x='%d' y='272' fill='#e9d5ff' font-family='sans-serif' font-size='14'>%s</text>"+
			"<text x='%d' y='%.0f' fill='#f4f6fb' font-family='sans-serif' font-size='15'>%.0f</text>",
			x, 250-h, h, x-4, e.Date[5:], x+12, 238-h, e.MobilityMinutes)
	}
	return "<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 740 300' width='740' height='300'>" +
		"<rect width='740' height='300' rx='20' fill='#170a1e'/>" +
		"<text x='30' y='42' fill='#f4f6fb' font-family='sans-serif' font-size='22' font-weight='bold'>ARA 1172 — movement minutes per day (demo)</text>" +
		bars + "</svg>\n"
}
