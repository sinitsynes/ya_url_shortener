package model

import (
	"encoding/json"
	"time"
)

type UnixTime time.Time

func (t UnixTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(t).Unix())
}

// Event представляет модель события аудита.
// generate:reset
type Event struct {
	Timestamp UnixTime `json:"ts"`
	Action    string   `json:"action"`
	UserID    string   `json:"user_id"`
	URL       string   `json:"url"`
}

func NewEvent(action, userID, url string) Event {
	return Event{
		Timestamp: UnixTime(time.Now()),
		Action:    action,
		UserID:    userID,
		URL:       url,
	}
}
