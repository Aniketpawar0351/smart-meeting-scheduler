package postgres

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strings"

	"github.com/Aniketpawar0351/smart-meeting-scheduler/domain"
	"github.com/jmoiron/sqlx"
)

type UserService struct {
	store *DBStore
	l     *slog.Logger
}

func NewUserService(store *DBStore, l *slog.Logger) *UserService {
	return &UserService{
		store: store,
		l:     l,
	}
}

// ----------------------------------------------------
// GetUserByID
// ----------------------------------------------------
func (s *UserService) GetUserByID(ctx context.Context, userID uint64) (*domain.User, error) {
	tx, err := s.store.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	user, err := findUserByID(ctx, tx, userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// ----------------------------------------------------
// GetUserCalendar
// ----------------------------------------------------
func (s *UserService) GetUserCalendar(ctx context.Context, userID uint64, tr domain.TimeRange) ([]*domain.Event, error) {
	tx, err := s.store.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Check if user exists before fetching events
	if _, err := findUserByID(ctx, tx, userID); err != nil {
		return nil, err
	}

	events, err := findUserEvents(ctx, tx, userID, tr)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// findUserByID retrieves a single user by ID.
func findUserByID(ctx context.Context, tx *Tx, id uint64) (*domain.User, error) {
	query := `
		SELECT id, email, name, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	var u domain.User
	err := tx.QueryRowContext(ctx, query, id).Scan(
		&u.ID, &u.Email, &u.Name, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &u, nil
}

// findUserEvents retrieves all events for a user in a given time range.
func findUserEvents(ctx context.Context, tx *Tx, userID uint64, tr domain.TimeRange) ([]*domain.Event, error) {
	where := []string{"ue.user_id = :user_id"}
	params := map[string]interface{}{
		"user_id": userID,
	}

	if !tr.Start.IsZero() {
		where = append(where, "e.start_time >= :start")
		params["start"] = tr.Start
	}
	if !tr.End.IsZero() {
		where = append(where, "e.end_time <= :end")
		params["end"] = tr.End
	}

	query := `
		SELECT e.id, e.event_name, e.start_time, e.end_time, e.meeting_id,
		       e.created_at, e.updated_at
		FROM events e
		JOIN user_event ue ON ue.event_id = e.id
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY e.start_time ASC
	`

	named, args, err := sqlx.Named(query, params)
	if err != nil {
		return nil, err
	}
	named = tx.Rebind(named)

	rows, err := tx.QueryContext(ctx, named, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]*domain.Event, 0)
	for rows.Next() {
		var e domain.Event
		if err := rows.Scan(
			&e.ID,
			&e.EventName,
			&e.StartTime,
			&e.EndTime,
			&e.MeetingID,
			&e.CreatedAt,
			&e.UpdatedAt,
		); err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return events, nil
}
