package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1620"`) ||
		!strings.Contains(rec.Body.String(), `"porta":16200`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"metrics"`) {
		t.Fatalf("demo: %d %s", rec.Code, rec.Body.String())
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{`"en":`, `"pt":`, `"es":`, "localStorage", "ara1620-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, `<html lang="en">`} {
		if !strings.Contains(pageHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "hero", "headline", "m1", "limits"} {
		if c := strings.Count(pageHTML, `"`+key+`":`); c != 3 {
			t.Fatalf("key %s appears %d times, want 3", key, c)
		}
	}
	if strings.Contains(pageHTML, "https://") || strings.Contains(pageHTML, "http://cdn") {
		t.Fatal("page must not load external resources")
	}
}

func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}

func TestAnalyzeRejectsGet(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/analyze", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("want 405, got %d", rec.Code)
	}
}
