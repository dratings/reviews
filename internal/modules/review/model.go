package review

import (
	"time"

	"github.com/google/uuid"
)

type Review struct {
	ID        uuid.UUID  `db:"id"`
	DriverID  uuid.UUID  `db:"driver_id"`
	AuthorID  uuid.UUID  `db:"author_id"`
	OrderID   *uuid.UUID `db:"order_id"`
	Rating    int16      `db:"rating"`
	Text      *string    `db:"text"`
	CreatedAt time.Time  `db:"created_at"`
}
