package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestTrilingualPage(t *testing.T) {
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1540-lang"} {
		if !strings.Contains(PAGE, want) {
			t.Fatalf("page missing %s", want)
		}
	}
	// Same i18n keys in en/pt/es dictionaries.
	re := regexp.MustCompile(`(?s)(en|pt|es):\{(.*?)\},?\n?\}?;`)
	_ = re
	keyRe := regexp.MustCompile(`"([a-z_]+)":`)
	parts := strings.Split(PAGE, `"pt": {`)
	if len(parts) != 2 {
		t.Fatal("pt dictionary not found")
	}
	enKeys := map[string]bool{}
	for _, m := range keyRe.FindAllStringSubmatch(parts[0], -1) {
		enKeys[m[1]] = true
	}
	rest := strings.Split(parts[1], `"es": {`)
	if len(rest) != 2 {
		t.Fatal("es dictionary not found")
	}
	for _, seg := range []string{rest[0], rest[1]} {
		keys := map[string]bool{}
		for _, m := range keyRe.FindAllStringSubmatch(seg, -1) {
			keys[m[1]] = true
		}
		for k := range enKeys {
			if k == "en" || k == "pt" || k == "es" {
				continue
			}
			if !keys[k] {
				t.Fatalf("missing i18n key %s", k)
			}
		}
	}
}
func TestReadmesLinkEachOther(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
func TestChartDeterministic(t *testing.T) {
	s, _ := Analyze(DemoInput())
	if ChartSVG(s) != ChartSVG(s) {
		t.Fatal("chart not deterministic")
	}
}
