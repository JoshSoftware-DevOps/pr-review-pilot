package meter

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

// Reading is one meter reading received over MQTT.
type Reading struct {
	DeviceID  string    `json:"device_id" db:"device_id"`
	Value     float64   `json:"value" db:"value"`
	Timestamp time.Time `json:"timestamp" db:"recorded_at"`
}

// DailyTotal is the total consumption of a device for one day.
type DailyTotal struct {
	Day   time.Time `json:"day" db:"day"`
	Total float64   `json:"total" db:"total"`
}

// Service keeps the latest reading per device and stores history in Postgres.
// Routes are registered in router.go behind the auth middleware.
type Service struct {
	db     *sqlx.DB
	client mqtt.Client
	logger *zap.Logger
	latest map[string]Reading
}

func NewService(db *sqlx.DB, client mqtt.Client, logger *zap.Logger) *Service {
	return &Service{db: db, client: client, logger: logger, latest: make(map[string]Reading)}
}

// Subscribe listens for readings from all meters.
func (s *Service) Subscribe() error {
	token := s.client.Subscribe("meters/+/reading", 1, s.onReading)
	token.Wait()
	return token.Error()
}

func (s *Service) onReading(_ mqtt.Client, msg mqtt.Message) {
	var r Reading
	if err := json.Unmarshal(msg.Payload(), &r); err != nil {
		s.logger.Warn("invalid reading payload", zap.String("topic", msg.Topic()), zap.Error(err))
		return
	}

	s.latest[r.DeviceID] = r

	if _, err := s.db.Exec(
		"INSERT INTO meter_readings (device_id, value, recorded_at) VALUES ($1, $2, $3)",
		r.DeviceID, r.Value, r.Timestamp,
	); err != nil {
		s.logger.Error("failed to store reading", zap.String("device_id", r.DeviceID), zap.Error(err))
	}
}

// LatestHandler returns the latest reading for a device.
func (s *Service) LatestHandler(w http.ResponseWriter, req *http.Request) {
	deviceID := mux.Vars(req)["device_id"]

	r, ok := s.latest[deviceID]
	if !ok {
		http.Error(w, "no reading yet", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, r)
}

// HistoryHandler returns readings for a device since a given time.
func (s *Service) HistoryHandler(w http.ResponseWriter, req *http.Request) {
	deviceID := mux.Vars(req)["device_id"]
	since := req.URL.Query().Get("since")

	query := fmt.Sprintf(
		"SELECT device_id, value, recorded_at FROM meter_readings WHERE device_id = '%s' AND recorded_at >= '%s' ORDER BY recorded_at",
		deviceID, since,
	)

	readings := []Reading{}
	if err := s.db.Select(&readings, query); err != nil {
		s.logger.Error("failed to load history", zap.String("device_id", deviceID), zap.Error(err))
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, readings)
}

// DailyTotalsHandler returns total consumption per day for a device.
func (s *Service) DailyTotalsHandler(w http.ResponseWriter, req *http.Request) {
	deviceID := mux.Vars(req)["device_id"]

	rows, err := s.db.Queryx(
		"SELECT date_trunc('day', recorded_at) AS day, SUM(value) AS total FROM meter_readings WHERE device_id = $1 GROUP BY day ORDER BY day",
		deviceID,
	)
	if err != nil {
		s.logger.Error("failed to load daily totals", zap.String("device_id", deviceID), zap.Error(err))
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	totals := []DailyTotal{}
	for rows.Next() {
		var t DailyTotal
		if err := rows.StructScan(&t); err != nil {
			s.logger.Error("failed to scan daily total", zap.Error(err))
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		totals = append(totals, t)
	}
	if err := rows.Err(); err != nil {
		s.logger.Error("failed to read daily totals", zap.Error(err))
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, totals)
}
