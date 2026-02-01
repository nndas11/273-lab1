package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func withLogging(service string, h func(http.ResponseWriter, *http.Request) (int, any)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		status, body := h(w, r)
		writeJSON(w, status, body)

		log.Printf("service=%s endpoint=%s status=%d latency_ms=%d",
			service, r.URL.Path, status, time.Since(start).Milliseconds())
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) (int, any) {
	return http.StatusOK, map[string]string{"status": "ok"}
}

func echoHandler(w http.ResponseWriter, r *http.Request) (int, any) {
	msg := r.URL.Query().Get("msg")
	return http.StatusOK, map[string]string{"echo": msg}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", withLogging("A", healthHandler))
	mux.HandleFunc("/echo", withLogging("A", echoHandler))

	log.Println("service=A listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
