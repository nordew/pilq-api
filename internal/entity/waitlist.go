package entity

import "time"

type WaitlistEntry struct {
	ID        string
	Email     string
	CreatedAt time.Time
}
