package domain

import (
	"time"
)

type Link struct {
	URL       string
	Visits    int
	CreatedAt time.Time
	LastSeen  time.Time
}
