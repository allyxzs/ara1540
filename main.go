package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func show(s Summary, lang string) {
	titles := map[string]string{"en": "ARA 1540 — Disability Rights Guide (demo, 2026-12-18)", "pt": "ARA 1540 — Guia de Direitos da Pessoa com Deficiência (demo, 2026-12-18)", "es": "ARA 1540 — Guía de Derechos de Personas con Discapacidad (demo, 2026-12-18)"}
	t, ok := titles[lang]
	if !ok {
		t = titles["en"]
	}
	fmt.Println(t)
	fmt.Printf("headline %s · status %s\n", s.Headline, s.Status)
	for _, m := range s.Metrics {
		fmt.Printf("- %s: %s\n", m.Label, m.Value)
	}
	for _, r := range s.Rows {
		fmt.Printf("  * %s — %s [%s]\n", r.Name, r.Detail, r.Status)
	}
	fmt.Printf("actions: %v\n", s.Actions)
}

func serve() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"agente":"ara1540","porta":15400}`)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		s, _ := Analyze(DemoInput())
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(s)
	})
	mux.HandleFunc("/api/analyze", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"POST only"}`, 405)
			return
		}
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, `{"error":"invalid json"}`, 400)
			return
		}
		s, err := Analyze(in)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":%q}`, err.Error()), 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(s)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, PAGE)
	})
	fmt.Println("ARA 1540 Disability Rights Guide at http://127.0.0.1:15400")
	_ = http.ListenAndServe("127.0.0.1:15400", mux)
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--lang" {
			lang = args[i+1]
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1540 1.0.0")
	case "demo":
		s, err := Analyze(DemoInput())
		if err != nil {
			panic(err)
		}
		show(s, lang)
	case "analyze":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1540 analyze exemplo/input.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			panic(err)
		}
		var in Input
		if err := json.Unmarshal(raw, &in); err != nil {
			panic(err)
		}
		s, err := Analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		s, _ := Analyze(DemoInput())
		if err := os.WriteFile(out, []byte(ChartSVG(s)), 0o644); err != nil {
			panic(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		serve()
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | analyze <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
