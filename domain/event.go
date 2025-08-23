package domain

import (
	"context"
	"time"
)

// Service interface for scheduling logic
type SchedulerService interface {
	// Core scheduling endpoint
	ScheduleMeeting(ctx context.Context, req ScheduleRequest) (*ScheduleResponse, error)
}

// Represents a calendar event
type Event struct {
	ID        uint      `json:"id"          db:"id"`
	EventName string    `json:"eventName"   db:"event_name"`
	StartTime time.Time `json:"startTime"   db:"start_time"`
	EndTime   time.Time `json:"endTime"     db:"end_time"`
	MeetingID string    `json:"meetingId"   db:"meeting_id"`
	CreatedAt time.Time `json:"createdAt"   db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt"   db:"updated_at"`
}

// Request payload for /schedule
type ScheduleRequest struct {
	ParticipantIDs  []uint    `json:"participantIds"`
	DurationMinutes int       `json:"durationMinutes"`
	TimeRange       TimeRange `json:"timeRange"`
}

// Success response
type ScheduleResponse struct {
	MeetingID      string    `json:"meetingId"`
	Title          string    `json:"title"`
	ParticipantIDs []uint    `json:"participantIds"`
	StartTime      time.Time `json:"startTime"`
	EndTime        time.Time `json:"endTime"`
}

// Helper struct for input time window
type TimeRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}
