package domain

import (
	"time"
)

type Link struct {
	Url       string
	Visits    int
	CreatedAt time.Time
	LastSeen  time.Time
}
