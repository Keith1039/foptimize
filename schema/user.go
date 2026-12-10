package schema

import (
	"github.com/google/uuid"
	"time"
)

type User struct {
	Id                  int         `json:"id" db:"id"`
	Sub                 uuid.UUID   `json:"sub" db:"sub"`
	Email               string      `json:"email" db:"email"`
	Activated           bool        `json:"activated" db:"activated"`
	RelevantAirports    []string    `json:"relevant_airports" db:"relevant_airports"`
	SubscribedCountries []string    `json:"subscribed_countries" db:"subscribed_countries"`
	Config              Config      `json:"config" db:"config"`
	EmailConfig         EmailConfig `json:"email_config" db:"email_config"`
	Threshold           int         `json:"threshold" db:"threshold"`
	CreatedAt           time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time   `json:"updated_at" db:"updated_at"`
}

type Users struct {
	Users []User `json:"users"`
}
