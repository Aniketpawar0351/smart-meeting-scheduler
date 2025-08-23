package domain

type UserEvent struct {
	ID      *uint `json:"id"     db:"id"`
	UserID  uint  `json:"userID" db:"user_id"`
	EventID uint  `json:"eventID"  db:"event_id"`
}
