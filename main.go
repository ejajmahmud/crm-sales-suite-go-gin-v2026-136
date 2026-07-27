package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type SystemStatus struct {
	App       string `json:"app"`
	Category  string `json:"category"`
	Tech      string `json:"tech"`
	Timestamp int64  `json:"timestamp"`
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		status := SystemStatus{
			App:       "crm-sales-suite-go-gin-v2026-136",
			Category:  "Enterprise CRM & Lead Portal",
			Tech:      "Go / Gin Engine",
			Timestamp: time.Now().Unix(),
		}
		json.NewEncoder(w).Encode(status)
	})

	fmt.Println("[crm-sales-suite-go-gin-v2026-136] Service starting on port :8080...")
	http.ListenAndServe(":8080", nil)
}
