package domain

import (
	"errors"
	"time"

)

var ErrNotFound = errors.New("строк не нашлось")

type Stats struct {
	URL       string    `json:"url"`
	Visits    int       `json:"visits"`
	CreatedAt time.Time `json:"createdAt"`
	LastVisit time.Time `json:"lastVisit"`
}
