package moderation

import (
	"time"

	"github.com/google/uuid"
)

type Moderation struct {
	ID          uuid.UUID `db:"id"`
	DriverID    uuid.UUID `db:"driver_id"`
	ModeratorID uuid.UUID `db:"moderator_id"`
	IsBlocked   bool      `db:"is_blocked"`
	Reason      string    `db:"reason"`
	CreatedAt   time.Time `db:"created_at"`
}
