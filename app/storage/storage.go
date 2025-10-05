package storage

import (
	"encoding/json"
	"time"
)

type Task struct {
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
	// Category string `json:"category"`
}

func (t Task) ToJSON() ([]byte, error) {
	return json.Marshal(t)
}

func (t Task) String() string {
	completedTip := " [ ] "
	if t.Completed {
		completedTip = " [X] "
	}
	return completedTip + t.Title + " (" + t.CreatedAt.Format("2006-01-02") + ")"
}
