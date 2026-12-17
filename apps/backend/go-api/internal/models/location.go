package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type Location struct {
	bun.BaseModel `bun:"table:locations,alias:l"`

	ID uuid.UUID `bun:"id,pk,type:uuid" json:"id"`

	Name      string  `bun:"name,notnull" json:"name"`
	Address   *string `bun:"address" json:"address,omitempty"`
	Latitude  float64 `bun:"latitude,notnull" json:"latitude"`
	Longitude float64 `bun:"longitude,notnull" json:"longitude"`

	PlaceID     *string `bun:"place_id" json:"place_id,omitempty"`
	Description *string `bun:"description" json:"description,omitempty"`

	CreatedAt time.Time `bun:"created_at,nullzero,default:current_timestamp" json:"created_at"`
	UpdatedAt time.Time `bun:"updated_at,nullzero,default:current_timestamp" json:"updated_at"`
}
