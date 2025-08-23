package http

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/Aniketpawar0351/smart-meeting-scheduler/domain"
	"github.com/Aniketpawar0351/smart-meeting-scheduler/pkg"
)

type UserService struct {
	Client *Client
}

// NewDialService returns a new instance of DialService.
func NewUserService(client *Client) *UserService {
	return &UserService{Client: client}
}
func (a *App) registerUserRoutes() {
	a.mux.HandleFunc("GET /users/{id}/calendar", a.handleUserCalender)
}

func (a *App) handleUserCalender(w http.ResponseWriter, r *http.Request) {
	// Extract user ID from the URL path
	id := r.PathValue("id")
	userID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		Error(w, r, pkg.Errorf(pkg.EINVALID, "invalid user ID format"))
		log.Printf("Error parsing user ID: %v", err)
		return
	}

	//  Check if the user exists
	_, err = a.UserService.GetUserByID(r.Context(), userID)
	if err != nil {
		if err.Error() == "user not found" {
			Error(w, r, pkg.Errorf(pkg.ENOTFOUND, "user not found"))
		} else {
			Error(w, r, err)
		}
		log.Printf("Error retrieving user: %v", err)
		return
	}

	// Parse query parameters ?start=...&end=...
	startStr := r.URL.Query().Get("start")
	endStr := r.URL.Query().Get("end")

	if startStr == "" || endStr == "" {
		Error(w, r, pkg.Errorf(pkg.EINVALID, "start and end query parameters are required"))
		return
	}

	start, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		Error(w, r, pkg.Errorf(pkg.EINVALID, "invalid start time format, must be RFC3339"))
		log.Printf("Error parsing start time: %v", err)
		return
	}

	end, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		Error(w, r, pkg.Errorf(pkg.EINVALID, "invalid end time format, must be RFC3339"))
		log.Printf("Error parsing end time: %v", err)
		return
	}

	// ✅ Step 3: Query the user's calendar events
	events, err := a.UserService.GetUserCalendar(r.Context(), userID, domain.TimeRange{
		Start: start,
		End:   end,
	})
	if err != nil {
		Error(w, r, err)
		log.Printf("Error retrieving calendar: %v", err)
		return
	}

	// ✅ Step 4: Return events as JSON
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(events); err != nil {
		Error(w, r, err)
		log.Printf("Error encoding calendar response: %v", err)
	}
}
