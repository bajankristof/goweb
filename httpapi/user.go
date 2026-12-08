package httpapi

import (
	"time"

	"github.com/google/uuid"
	"github.com/guregu/null/v6"
)

type User struct {
	ID          uuid.UUID   `json:"id"`
	Email       string      `json:"email"`
	DisplayName null.String `json:"displayName"`
	CreatedAt   time.Time   `json:"createdAt"`
	UpdatedAt   time.Time   `json:"updatedAt"`
}

func (User) JSendKey() string {
	return "user"
}
