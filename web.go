package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type analyzeRequest struct {
	Records   []Record `json:"records"`
	Registros []Record `json:"registros"`
}

func (r analyzeRequest) all() []Record {
	if len(r.Records) > 0 {
		return r.Records
	}
	return r.Registros
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": AgentName, "porta": Port})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		s, _ := Analyze(DemoRecords())
		writeJSON(w, 200, s)
	})
	mux.HandleFunc("/api/analyze", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var req analyzeRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
			return
		}
		s, err := Analyze(req.all())
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, s)
	})
	return mux
}

func serve() error {
	fmt.Printf("ARA 1132 Posture Diary at http://127.0.0.1:%d\n", Port)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Port), handler())
}
