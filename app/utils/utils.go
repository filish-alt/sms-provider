package utils

import (
	"database/sql"

	"github.com/google/uuid"
)

func UuidToNull(id uuid.UUID) uuid.NullUUID {
	return uuid.NullUUID{UUID: id, Valid: true}
}

func StringToNull(id string) sql.NullString {
	return sql.NullString{String: id, Valid: true}
}