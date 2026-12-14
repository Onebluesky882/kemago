package utils

import "github.com/google/uuid"

func NewUUID() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}
	return id
}

// Parse string to UUID

func ParseUUID(value string) (uuid.UUID, error) {
	return uuid.Parse(value)
}
