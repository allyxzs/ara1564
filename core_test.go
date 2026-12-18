package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDemoGuide(t *testing.T) {
	r, err := DemoResult()
	if err != nil {
		t.Fatal(err)
	}
	if r.KPIs[0].Value != "5" || r.KPIs[1].Value != "3" || r.KPIs[2].Value != "4" {
		t.Fatalf("%+v", r.KPIs)
	}
	if r.Items[0].Value != "CC BY" {
		t.Fatal("most permissive first")
	}
}
func TestLicenseCatalog(t *testing.T) {
	if licenses["cc-by"].Commercial != true || licenses["cc-by-nc"].Commercial != false {
		t.Fatal("commercial flags")
	}
	if licenses["cc-by-sa"].ShareAlike != true || licenses["cc-by-nd"].Derivatives != false {
		t.Fatal("sa/nd flags")
	}
	if licenses["cc0"].Permissive != 100 {
		t.Fatal("cc0")
	}
}
func TestFlagsAndErrors(t *testing.T) {
	w := Work{Title: "x", Year: 2026, License: "???", Collaborators: 2, Published: true}
	if len(flagsFor(w)) != 3 {
		t.Fatalf("%v", flagsFor(w))
	}
	if _, err := Guide(Input{}); err == nil {
		t.Fatal("empty works")
	}
	if _, err := AnalyzeJSON([]byte("{bad")); err == nil {
		t.Fatal("bad json")
	}
}

func TestHealthDemoPost(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":15640`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"kpis"`) {
		t.Fatal("demo")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", apiRoute, strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
}
func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{`"en":`, `"pt":`, `"es":`, "localStorage", "ara1564-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "indicators", "next_steps", "run", "limits", "hero"} {
		if n := strings.Count(pageHTML, `"`+key+`":`); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}
func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "127.0.0.1:15640"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "ARA 1564") {
		t.Fatal("chart")
	}
}
