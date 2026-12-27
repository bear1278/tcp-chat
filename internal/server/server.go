package server

import (
	"encoding/json"
	"fmt"
	"github.com/bear1278/tcp-chat/internal/domain"
	"github.com/bear1278/tcp-chat/internal/hub"
	"net/http"
	"time"
)

var startTime = time.Now()

func StartHTTPMonitoring(hub *hub.Hub, port string) {
	http.HandleFunc("/stats", handleStatsEndpoint(hub))
	http.HandleFunc("/health", handleHealthEndpoint(hub))
	go http.ListenAndServe(":"+port, nil)
}

func handleHealthEndpoint(hub *hub.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		health := domain.HealthStatus{
			Status:            "healthy",
			ActiveConnections: hub.GetClientCount(),
			UptimeSeconds:     int64(time.Since(startTime).Seconds()),
		}
		resp, err := json.Marshal(health)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		fmt.Fprint(w, string(resp))
	}
}

func handleStatsEndpoint(hub *hub.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hub.ServerStats.ActiveConnections = hub.GetClientCount()
		hub.ServerStats.UptimeSeconds = int64(time.Since(startTime).Seconds())
		resp, err := json.Marshal(hub.ServerStats)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
		}
		fmt.Fprint(w, string(resp))
	}
}
