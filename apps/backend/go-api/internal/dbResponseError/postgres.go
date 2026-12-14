package dberror

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

func MapUniqueViolation(error error, constraint string, target error) error {
	var pgErr *pgconn.PgError
	if errors.As(error, &pgErr) {
		if pgErr.Code == "23505" && pgErr.ConstraintName == constraint {
			return target
		}
	}
	return error
}
