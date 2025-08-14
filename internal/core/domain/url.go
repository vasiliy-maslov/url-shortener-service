package domain

import "time"

type URL struct {
	Alias     string    `json:"alias"`
	Original  string    `json:"original"`
	CreatedAt time.Time `json:"created_at"`
}
