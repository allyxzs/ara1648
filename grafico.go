package main

import "fmt"

// ChartSVG renders the deterministic current-budget chart.
func ChartSVG() string {
	rep, _ := Plan(DemoRequest())
	bars := ""
	colors := []string{"#22d3ee", "#818cf8", "#34d399", "#facc15"}
	for i, s := range rep.Sensors {
		y := 96 + i*74
		w := s.CurrentMA / usbLimitMA * 430
		if w < 8 {
			w = 8
		}
		bars += fmt.Sprintf("<text x=\"36\" y=\"%d\" fill=\"#e0f7ff\" font-family=\"system-ui\" font-size=\"17\">%s %s</text><rect x=\"190\" y=\"%d\" width=\"%.1f\" height=\"30\" rx=\"9\" fill=\"%s\"/><text x=\"%.1f\" y=\"%d\" fill=\"#fff\" font-family=\"system-ui\" font-size=\"16\">%.1f mA</text>",
			y+21, s.Name, s.Pin, y, w, colors[i%len(colors)], 198+w, y+21, s.CurrentMA)
	}
	usbX := 190.0 + 430.0
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 640 480\"><rect width=\"640\" height=\"480\" rx=\"24\" fill=\"#04141c\"/><text x=\"36\" y=\"50\" fill=\"#ecfeff\" font-family=\"system-ui\" font-size=\"23\" font-weight=\"700\">ARA 1648 · current budget (total %.1f mA)</text>%s<line x1=\"%.0f\" y1=\"80\" x2=\"%.0f\" y2=\"420\" stroke=\"#f87171\" stroke-width=\"3\" stroke-dasharray=\"7 6\"/><text x=\"%.0f\" y=\"445\" fill=\"#fca5a5\" font-family=\"system-ui\" font-size=\"15\">USB 500 mA</text></svg>\n",
		rep.TotalCurrentMA, bars, usbX, usbX, usbX-52)
}
