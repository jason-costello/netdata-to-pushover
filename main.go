package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type NetdataAlert struct {
	Message                        string            `json:"message"`
	Alert                          string            `json:"alert"`
	Info                           string            `json:"info"`
	Chart                          string            `json:"chart"`
	Context                        string            `json:"context"`
	Space                          string            `json:"space"`
	Rooms                          map[string]string `json:"Rooms"`
	Family                         string            `json:"family"`
	Class                          string            `json:"class"`
	Severity                       string            `json:"severity"`
	Date                           string            `json:"date"`
	Duration                       string            `json:"duration"`
	AdditionalActiveCriticalAlerts int               `json:"additional_active_critical_alerts"`
	AdditionalActiveWarningAlerts  int               `json:"additional_active_warning_alerts"`
	AlertURL                       string            `json:"alert_url"`
}

type PushoverRequest struct {
	Token     string `json:"token"`
	User      string `json:"user"`
	Message   string `json:"message"`
	Title     string `json:"title"`
	Priority  int    `json:"priority"`
	Timestamp int64  `json:"timestamp"`
}

func main() {
	pushoverToken := os.Getenv("PUSHOVER_TOKEN")
	pushoverUser := os.Getenv("PUSHOVER_USER")
	challengeSecret := os.Getenv("CHALLENGE_SECRET")
	port := os.Getenv("PORT")

	if pushoverToken == "" || pushoverUser == "" {
		log.Fatal("PUSHOVER_TOKEN and PUSHOVER_USER environment variables are required")
	}

	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request) {
		// Handle challenge token for webhook verification
		if crcToken := r.URL.Query().Get("crc_token"); crcToken != "" {
			if challengeSecret == "" {
				http.Error(w, "Challenge secret not configured", http.StatusInternalServerError)

				return
			}

			mac := hmac.New(sha256.New, []byte(challengeSecret))
			mac.Write([]byte(crcToken))
			hash := mac.Sum(nil)

			response := map[string]string{
				"response_token": "sha256=" + base64.StdEncoding.EncodeToString(hash),
			}

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(response)

			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)

			return
		}

		var alert NetdataAlert
		if err := json.NewDecoder(r.Body).Decode(&alert); err != nil {
			log.Printf("Failed to decode webhook: %v", err)
			http.Error(w, "Bad request", http.StatusBadRequest)

			return
		}

		priority := 0
		if strings.ToLower(alert.Severity) == "critical" {
			priority = 1
		}

		title := fmt.Sprintf("Netdata Alert: %s", alert.Alert)
		message := fmt.Sprintf("Chart: %s\nSeverity: %s\nDuration: %s\n\n%s",
			alert.Chart, alert.Severity, alert.Duration, alert.Message)

		if alert.Info != "" {
			message += "\n\nInfo: " + alert.Info
		}

		if alert.Space != "" {
			message += "\nSpace: " + alert.Space
		}

		var timestamp int64
		if alert.Date != "" {
			if t, err := time.Parse(time.RFC3339, alert.Date); err == nil {
				timestamp = t.Unix()
			}
		}

		pushoverReq := PushoverRequest{
			Token:     pushoverToken,
			User:      pushoverUser,
			Message:   message,
			Title:     title,
			Priority:  priority,
			Timestamp: timestamp,
		}

		if err := sendToPushover(pushoverReq); err != nil {
			log.Printf("Failed to send to Pushover: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)

			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	log.Printf("Starting server on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func sendToPushover(req PushoverRequest) error {
	data := url.Values{
		"token":     {req.Token},
		"user":      {req.User},
		"message":   {req.Message},
		"title":     {req.Title},
		"priority":  {fmt.Sprintf("%d", req.Priority)},
		"timestamp": {fmt.Sprintf("%d", req.Timestamp)},
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.PostForm("https://api.pushover.net/1/messages.json", data)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("pushover API returned status %d", resp.StatusCode)
	}

	return nil
}
