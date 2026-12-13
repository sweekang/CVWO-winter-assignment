package dataaccess

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

/*
Note: While 2030S has said not to use errors as a control flow,
I argue that this is required for the following:
- the uniqueness check has to happen only on insert
- this is more of "propogation" of the error to the frontend user, without exposing internals
*/

const sqlStateUniqueViolation = "23505"

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) &&
		pgErr.Code == sqlStateUniqueViolation &&
		pgErr.ConstraintName == constraint
}
