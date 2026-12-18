package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestDemoPlan(t *testing.T) {
	rep, err := Plan(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Sensors) != 4 || rep.TotalSamples != 1800+720+3600+3600 {
		t.Fatalf("sensors/samples: %+v", rep)
	}
	if math.Abs(rep.TotalCurrentMA-90.5) > 1e-9 || !rep.USBOk {
		t.Fatalf("current %.2f usb %v", rep.TotalCurrentMA, rep.USBOk)
	}
	if math.Abs(rep.BatteryHours-2000.0/90.5) > 1e-9 {
		t.Fatalf("battery %.3f", rep.BatteryHours)
	}
	if len(rep.Warnings) != 0 {
		t.Fatalf("warnings %v", rep.Warnings)
	}
}

func TestPinConflictAndMismatch(t *testing.T) {
	rep, err := Plan(PlanRequest{Sensors: []Sensor{
		{Name: "a", Pin: "D2", Kind: "digital", CurrentMA: 1, SampleMS: 1000},
		{Name: "b", Pin: "D2", Kind: "digital", CurrentMA: 1, SampleMS: 1000},
		{Name: "c", Pin: "D4", Kind: "analog", CurrentMA: 1, SampleMS: 1000},
		{Name: "d", Pin: "D4", Kind: "pwm", CurrentMA: 1, SampleMS: 1000},
	}})
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(rep.Warnings, " | ")
	for _, want := range []string{"pin conflict", "analog sensor needs A0-A5", "not PWM-capable"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in %q", want, joined)
		}
	}
}

func TestI2CSharedAndUSBOver(t *testing.T) {
	rep, err := Plan(PlanRequest{Sensors: []Sensor{
		{Name: "oled", Pin: "SDA", Kind: "i2c", CurrentMA: 300, SampleMS: 1000},
		{Name: "rtc", Pin: "SDA", Kind: "i2c", CurrentMA: 300, SampleMS: 1000},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.USBOk {
		t.Fatal("expected USB over budget")
	}
	if strings.Contains(strings.Join(rep.Warnings, " "), "pin conflict") {
		t.Fatalf("I2C sharing must not conflict: %v", rep.Warnings)
	}
}

func TestValidation(t *testing.T) {
	for _, req := range []PlanRequest{
		{},
		{Sensors: []Sensor{{Name: "x", Pin: "D99", Kind: "digital", SampleMS: 1}}},
		{Sensors: []Sensor{{Name: "x", Pin: "D2", Kind: "magic", SampleMS: 1}}},
		{Sensors: []Sensor{{Name: "x", Pin: "D2", Kind: "digital", SampleMS: 0}}},
	} {
		if _, err := Plan(req); err == nil {
			t.Fatalf("expected error for %+v", req)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "USB 500 mA") {
		t.Fatal("chart not deterministic")
	}
}

func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(raw), other) {
				t.Fatalf("%s missing link %s", f, other)
			}
		}
	}
}
