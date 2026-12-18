package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoPlan(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if health["agente"] != "ara1648" || health["porta"] != float64(16480) {
		t.Fatalf("health %+v", health)
	}
	resp, err = http.Post(srv.URL+"/api/plan", "application/json",
		strings.NewReader(`{"sensors":[{"name":"DHT22","pin":"D2","kind":"digital","current_ma":2.5,"sample_ms":2000}]}`))
	if err != nil {
		t.Fatal(err)
	}
	var rep Report
	if err := json.NewDecoder(resp.Body).Decode(&rep); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(rep.Sensors) != 1 || rep.Sensors[0].Samples != 1800 {
		t.Fatalf("plan %+v", rep)
	}
}

func TestPageTrilingual(t *testing.T) {
	for _, frag := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1648-lang")||"en"`,
		"Arduino Experiment Planner", "Planejador de Experimentos Arduino",
		"Planificador de Experimentos Arduino", "Breadboard pin map",
		"Mapa de pinos da protoboard", "Mapa de pines de la protoboard"} {
		if !strings.Contains(pageHTML, frag) {
			t.Fatalf("page missing %q", frag)
		}
	}
	for _, key := range []string{`"title":`, `"subtitle":`, `"hero":`, `"analyze":`, `"limits":`} {
		if c := strings.Count(pageHTML, key); c != 3 {
			t.Fatalf("i18n key %s appears %d times, want 3", key, c)
		}
	}
}
