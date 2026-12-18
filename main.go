package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func show(rep Report, lang string) {
	titles := map[string]string{
		"en": "ARA 1648 — Arduino Experiment Planner (demo, 2026-12-18)",
		"pt": "ARA 1648 — Planejador de Experimentos Arduino (demo, 2026-12-18)",
		"es": "ARA 1648 — Planificador de Experimentos Arduino (demo, 2026-12-18)",
	}
	title, ok := titles[lang]
	if !ok {
		title = titles["en"]
	}
	fmt.Println(title)
	for _, s := range rep.Sensors {
		fmt.Printf("- %-12s %-4s %-7s %5.1f mA  every %d ms  %d samples\n",
			s.Name, s.Pin, s.Kind, s.CurrentMA, s.SampleMS, s.Samples)
	}
	usb := "USB ok"
	if !rep.USBOk {
		usb = "USB OVER BUDGET"
	}
	fmt.Printf("%d sensors · total %.1f mA (board %.0f + sensors %.1f) · battery ~%.1f h · %s\n",
		len(rep.Sensors), rep.TotalCurrentMA, rep.BoardCurrentMA, rep.SensorCurrentMA, rep.BatteryHours, usb)
	for _, w := range rep.Warnings {
		fmt.Println("warning:", w)
	}
}

func main() {
	args := os.Args[1:]
	lang := "en"
	filtered := args[:0]
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
			continue
		}
		filtered = append(filtered, args[i])
	}
	args = filtered
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1648 1.0.0")
	case "demo":
		rep, err := Plan(DemoRequest())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(rep, lang)
	case "plan", "planejar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1648 plan exemplo/experimento.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req PlanRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, "invalid JSON:", err)
			os.Exit(1)
		}
		rep, err := Plan(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(rep, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
