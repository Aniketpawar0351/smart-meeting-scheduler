package http

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/Aniketpawar0351/smart-meeting-scheduler/domain"
	"github.com/Aniketpawar0351/smart-meeting-scheduler/pkg"
)

type SchedulerService struct {
	Client *Client
}

// NewDialService returns a new instance of DialService.
func NewSchedulerService(client *Client) *SchedulerService {
	return &SchedulerService{Client: client}
}

func (a *App) registerSchedulerRoutes() {
	a.mux.HandleFunc("POST /schedule", a.handleScheduleMeeting)
}

func (a *App) handleScheduleMeeting(w http.ResponseWriter, r *http.Request) {
	var req domain.ScheduleRequest

	// Parse JSON body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, r, pkg.Errorf(pkg.EINVALID, "invalid request body"))
		log.Printf("Error decoding schedule request: %v", err)
		return
	}

	// Call scheduler service
	res, err := a.SchedulerService.ScheduleMeeting(r.Context(), req)
	if err != nil {
		if err.Error() == "no available time slot found" {
			http.Error(w, `{"error":"No available time slot found for all participants."}`, http.StatusConflict)
			return
		}
		if err.Error() == "user not found" {
			Error(w, r, pkg.Errorf(pkg.ENOTFOUND, "user not found"))
		} else {
			Error(w, r, err)
		}
		// Error(w, r, err)
		log.Printf("Error scheduling meeting: %v", err)
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(res); err != nil {
		Error(w, r, err)
		log.Printf("Error encoding schedule response: %v", err)
	}
}
