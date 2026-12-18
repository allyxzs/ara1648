package main

import (
	"fmt"
	"math"
	"strings"
)

// Sensor is one planned device on the breadboard.
type Sensor struct {
	Name      string  `json:"name"`
	Pin       string  `json:"pin"`
	Kind      string  `json:"kind"` // digital | analog | pwm | i2c
	CurrentMA float64 `json:"current_ma"`
	SampleMS  int     `json:"sample_ms"`
}

// PlanRequest is the experiment to plan on paper.
type PlanRequest struct {
	Board       string   `json:"board"`
	DurationMin float64  `json:"duration_min"`
	BatteryMAh  float64  `json:"battery_mah"`
	Sensors     []Sensor `json:"sensors"`
}

// SensorReport enriches a sensor with its sample count.
type SensorReport struct {
	Sensor
	Samples int `json:"samples"`
}

// Report is the full wiring/power plan.
type Report struct {
	Board           string         `json:"board"`
	Sensors         []SensorReport `json:"sensors"`
	BoardCurrentMA  float64        `json:"board_current_ma"`
	SensorCurrentMA float64        `json:"sensor_current_ma"`
	TotalCurrentMA  float64        `json:"total_current_ma"`
	USBOk           bool           `json:"usb_ok"`
	BatteryHours    float64        `json:"battery_hours"`
	TotalSamples    int            `json:"total_samples"`
	Warnings        []string       `json:"warnings"`
	Steps           []string       `json:"steps"`
}

const boardCurrentMA = 45.0 // typical Uno-class board, planning estimate
const usbLimitMA = 500.0

var pwmPins = map[string]bool{"D3": true, "D5": true, "D6": true, "D9": true, "D10": true, "D11": true}

func pinClass(pin string) string {
	pin = strings.ToUpper(strings.TrimSpace(pin))
	if pin == "SDA" || pin == "SCL" {
		return "i2c"
	}
	if len(pin) >= 2 && pin[0] == 'A' && pin[1] >= '0' && pin[1] <= '5' && len(pin) == 2 {
		return "analog"
	}
	if len(pin) >= 2 && pin[0] == 'D' {
		var num int
		if _, err := fmt.Sscanf(pin[1:], "%d", &num); err == nil && num >= 2 && num <= 13 {
			return "digital"
		}
	}
	return ""
}

// Plan validates pins, conflicts and power for an experiment.
func Plan(req PlanRequest) (Report, error) {
	if len(req.Sensors) == 0 {
		return Report{}, fmt.Errorf("at least one sensor is required")
	}
	if req.DurationMin <= 0 {
		req.DurationMin = 60
	}
	board := req.Board
	if board == "" {
		board = "Uno"
	}
	rep := Report{Board: board, BoardCurrentMA: boardCurrentMA, Warnings: []string{}}
	seen := map[string]string{}
	for _, s := range req.Sensors {
		s.Pin = strings.ToUpper(strings.TrimSpace(s.Pin))
		s.Kind = strings.ToLower(strings.TrimSpace(s.Kind))
		if s.Name == "" {
			return Report{}, fmt.Errorf("sensor name must not be empty")
		}
		class := pinClass(s.Pin)
		if class == "" {
			return Report{}, fmt.Errorf("sensor %s: unknown pin %q (use D2-D13, A0-A5, SDA, SCL)", s.Name, s.Pin)
		}
		if s.CurrentMA < 0 || math.IsNaN(s.CurrentMA) || math.IsInf(s.CurrentMA, 0) {
			return Report{}, fmt.Errorf("sensor %s: current_ma must be finite and >= 0", s.Name)
		}
		if s.SampleMS <= 0 {
			return Report{}, fmt.Errorf("sensor %s: sample_ms must be > 0", s.Name)
		}
		switch s.Kind {
		case "digital":
			if class != "digital" {
				rep.Warnings = append(rep.Warnings, fmt.Sprintf("%s: digital sensor on %s pin %s", s.Name, class, s.Pin))
			}
		case "analog":
			if class != "analog" {
				rep.Warnings = append(rep.Warnings, fmt.Sprintf("%s: analog sensor needs A0-A5, got %s", s.Name, s.Pin))
			}
		case "pwm":
			if !pwmPins[s.Pin] {
				rep.Warnings = append(rep.Warnings, fmt.Sprintf("%s: pin %s is not PWM-capable (D3,D5,D6,D9,D10,D11)", s.Name, s.Pin))
			}
		case "i2c":
			if class != "i2c" {
				rep.Warnings = append(rep.Warnings, fmt.Sprintf("%s: I2C device should use SDA/SCL, got %s", s.Name, s.Pin))
			}
		default:
			return Report{}, fmt.Errorf("sensor %s: kind must be digital|analog|pwm|i2c", s.Name)
		}
		if prev, ok := seen[s.Pin]; ok && s.Kind != "i2c" {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("pin conflict: %s and %s both on %s", prev, s.Name, s.Pin))
		}
		seen[s.Pin] = s.Name
		samples := int(req.DurationMin * 60 * 1000 / float64(s.SampleMS))
		rep.Sensors = append(rep.Sensors, SensorReport{Sensor: s, Samples: samples})
		rep.SensorCurrentMA += s.CurrentMA
		rep.TotalSamples += samples
		rep.Steps = append(rep.Steps, fmt.Sprintf("Wire %s (%s) to %s, power from 5V rail, common GND; sample every %d ms.", s.Name, s.Kind, s.Pin, s.SampleMS))
	}
	rep.TotalCurrentMA = rep.BoardCurrentMA + rep.SensorCurrentMA
	rep.USBOk = rep.TotalCurrentMA <= usbLimitMA
	if !rep.USBOk {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("total %.1f mA exceeds the 500 mA USB budget — use an external supply", rep.TotalCurrentMA))
	}
	if req.BatteryMAh > 0 && rep.TotalCurrentMA > 0 {
		rep.BatteryHours = req.BatteryMAh / rep.TotalCurrentMA
	}
	return rep, nil
}

// DemoRequest is the deterministic fictional experiment.
func DemoRequest() PlanRequest {
	return PlanRequest{Board: "Uno", DurationMin: 60, BatteryMAh: 2000, Sensors: []Sensor{
		{Name: "DHT22", Pin: "D2", Kind: "digital", CurrentMA: 2.5, SampleMS: 2000},
		{Name: "soil probe", Pin: "A0", Kind: "analog", CurrentMA: 15, SampleMS: 5000},
		{Name: "light sensor", Pin: "A1", Kind: "analog", CurrentMA: 8, SampleMS: 1000},
		{Name: "OLED display", Pin: "SDA", Kind: "i2c", CurrentMA: 20, SampleMS: 1000},
	}}
}
