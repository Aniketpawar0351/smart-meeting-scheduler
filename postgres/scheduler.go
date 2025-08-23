package postgres

import (
	"context"
	"errors"
	"log/slog"
	"sort"
	"time"

	"github.com/Aniketpawar0351/smart-meeting-scheduler/domain"
)

type SchedulerService struct {
	store *DBStore
	l     *slog.Logger
}

func NewSchedulerService(store *DBStore, l *slog.Logger) *SchedulerService {
	return &SchedulerService{store: store, l: l}
}

// ----------------------------------------------------
// ScheduleMeeting
// ----------------------------------------------------
func (s *SchedulerService) ScheduleMeeting(ctx context.Context, req domain.ScheduleRequest) (*domain.ScheduleResponse, error) {
	tx, err := s.store.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Verify all participants exist
	for _, uid := range req.ParticipantIDs {
		if _, err := findUserByID(ctx, tx, uint64(uid)); err != nil {
			return nil, errors.New("user not found")
		}
	}

	//  Collect all events for participants
	allBusy := make(map[uint][]domain.Event)
	for _, uid := range req.ParticipantIDs {
		events, err := findUserEvents(ctx, tx, uint64(uid), req.TimeRange)
		if err != nil {
			return nil, err
		}
		allBusy[uid] = flatten(events)
	}

	// Collect all busy events across participants into one slice
	var mergedBusy []domain.Event
	for _, evts := range allBusy {
		mergedBusy = append(mergedBusy, evts...)
	}

	// Find first common free slot
	// Find first available slot
	slotStart, slotEnd, ok := findAvailableSlot(mergedBusy, req.TimeRange, req.DurationMinutes)
	if !ok {
		return nil, errors.New("no available time slot found")
	}

	// Insert meeting into events table
	var eventID int
	insertEvent := `
		INSERT INTO events (event_name, start_time, end_time, meeting_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, now(), now())
		RETURNING id
	`
	meetingID := "meeting-" + time.Now().Format("20060102150405") // simple unique string
	err = tx.QueryRowContext(ctx, insertEvent,
		"New Meeting", slotStart, slotEnd, meetingID,
	).Scan(&eventID)
	if err != nil {
		return nil, err
	}

	// Link participants in user_event
	for _, uid := range req.ParticipantIDs {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO user_event (user_id, event_id) VALUES ($1, $2)`,
			uid, eventID,
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Step 6: Return response
	return &domain.ScheduleResponse{
		MeetingID:      meetingID,
		Title:          "New Meeting",
		ParticipantIDs: req.ParticipantIDs,
		StartTime:      slotStart,
		EndTime:        slotEnd,
	}, nil
}

// ----------------------------------------------------
// Helpers
// ----------------------------------------------------

// flatten []*Event -> []Event
func flatten(events []*domain.Event) []domain.Event {
	out := make([]domain.Event, len(events))
	for i, e := range events {
		out[i] = *e
	}
	return out
}

// findAvailableSlots returns the first slot that can fit the requested duration
// mergeEvents merges overlapping intervals into a single busy list
func mergeEvents(events []domain.Event) []domain.Event {
	if len(events) == 0 {
		return nil
	}

	sort.Slice(events, func(i, j int) bool {
		return events[i].StartTime.Before(events[j].StartTime)
	})

	merged := []domain.Event{events[0]}
	for _, e := range events[1:] {
		last := &merged[len(merged)-1]
		if e.StartTime.Before(last.EndTime) || e.StartTime.Equal(last.EndTime) {
			// Overlap → extend end time if needed
			if e.EndTime.After(last.EndTime) {
				last.EndTime = e.EndTime
			}
		} else {
			// Non-overlapping → push
			merged = append(merged, e)
		}
	}
	return merged
}

func findAvailableSlot(busy []domain.Event, tr domain.TimeRange, durationMinutes int) (time.Time, time.Time, bool) {
	duration := time.Duration(durationMinutes) * time.Minute

	//  Clamp events to timeRange
	clipped := make([]domain.Event, 0)
	for _, e := range busy {
		if e.EndTime.Before(tr.Start) || e.StartTime.After(tr.End) {
			continue
		}
		if e.StartTime.Before(tr.Start) {
			e.StartTime = tr.Start
		}
		if e.EndTime.After(tr.End) {
			e.EndTime = tr.End
		}
		clipped = append(clipped, e)
	}

	// Merge overlaps
	merged := mergeEvents(clipped)

	//Compute free slots
	freeSlots := make([][2]time.Time, 0)
	curr := tr.Start
	for _, e := range merged {
		if e.StartTime.After(curr) {
			freeSlots = append(freeSlots, [2]time.Time{curr, e.StartTime})
		}
		if e.EndTime.After(curr) {
			curr = e.EndTime
		}
	}
	if curr.Before(tr.End) {
		freeSlots = append(freeSlots, [2]time.Time{curr, tr.End})
	}

	//Scan free slots minute-by-minute
	for _, slot := range freeSlots {
		start := slot[0]
		for t := start; t.Add(duration).Before(slot[1]) || t.Add(duration).Equal(slot[1]); t = t.Add(1 * time.Minute) {
			end := t.Add(duration)
			//enforce strictly inside timeRange
			if end.After(tr.End) {
				continue
			}
			return t, end, true
		}
	}

	return time.Time{}, time.Time{}, false
}
