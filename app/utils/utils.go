package utils

import "github.com/google/uuid"

func UuidToNull(id uuid.UUID) uuid.NullUUID {
	return uuid.NullUUID{UUID: id, Valid: true}
}