package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

var client = &http.Client{Timeout: 1 * time.Second}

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

func callEchoHandler(w http.ResponseWriter, r *http.Request) (int, any) {
	msg := r.URL.Query().Get("msg")

	aURL := fmt.Sprintf("http://127.0.0.1:8080/echo?msg=%s", url.QueryEscape(msg))
	resp, err := client.Get(aURL)
	if err != nil {
		log.Printf("service=B endpoint=/call-echo status=error error=%q", err.Error())
		return http.StatusServiceUnavailable, map[string]any{
			"service_b": "ok",
			"service_a": "unavailable",
			"error":     err.Error(),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		errMsg := fmt.Sprintf("service-a returned status=%d body=%q", resp.StatusCode, string(bodyBytes))
		log.Printf("service=B endpoint=/call-echo status=error error=%q", errMsg)
		return http.StatusServiceUnavailable, map[string]any{
			"service_b": "ok",
			"service_a": "unavailable",
			"error":     errMsg,
		}
	}

	var data map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		log.Printf("service=B endpoint=/call-echo status=error error=%q", err.Error())
		return http.StatusServiceUnavailable, map[string]any{
			"service_b": "ok",
			"service_a": "unavailable",
			"error":     "invalid response from service-a",
		}
	}

	return http.StatusOK, map[string]any{
		"service_b": "ok",
		"service_a": data,
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", withLogging("B", healthHandler))
	mux.HandleFunc("/call-echo", withLogging("B", callEchoHandler))

	log.Println("service=B listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", mux))
}
