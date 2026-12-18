package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	srv := httptest.NewServer(handler(19760))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	if health["ok"] != true || health["agente"] != "ara1976" {
		t.Fatalf("health: %v", health)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("demo: %v %v", resp, err)
	}
	resp, err = http.Post(srv.URL+"/api/plate", "application/json", strings.NewReader(`{"flower":"rose","servings":2,"source":"trusted_grower","confirmed":"confirmed","allergy":"none"}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("post: %v %v", resp, err)
	}
}

func TestPageI18nAndReadmes(t *testing.T) {
	for _, lab := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage"} {
		if !strings.Contains(paginaHTML, lab) {
			t.Fatalf("page missing %s", lab)
		}
	}
	raw := strings.Split(strings.Split(paginaHTML, "var I18N=")[1], ";\nvar FIELDS")[0]
	var i18n map[string]map[string]string
	if err := json.Unmarshal([]byte(raw), &i18n); err != nil {
		t.Fatal(err)
	}
	if len(i18n) != 3 || len(i18n["en"]) != len(i18n["pt"]) || len(i18n["pt"]) != len(i18n["es"]) {
		t.Fatalf("i18n parity: %d %d %d", len(i18n["en"]), len(i18n["pt"]), len(i18n["es"]))
	}
	for k := range i18n["en"] {
		if _, ok := i18n["pt"][k]; !ok {
			t.Fatalf("pt missing %s", k)
		}
		if _, ok := i18n["es"][k]; !ok {
			t.Fatalf("es missing %s", k)
		}
	}
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(data), other) {
				t.Fatalf("%s -> %s", name, other)
			}
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "<svg") {
		t.Fatal("grafico")
	}
}
