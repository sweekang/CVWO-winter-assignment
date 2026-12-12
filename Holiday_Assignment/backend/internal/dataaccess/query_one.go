package dataaccess

import (
	"context"
	"fmt"
)

func QueryOne[E, D any](
	ctx context.Context,
	query func(context.Context) (E, error),
	mapRow func(E) D,
) (D, error) {
	var zero D

	row, err := query(ctx)
	if err != nil {
		return zero, fmt.Errorf("query rows: %w", err)
	}

	return mapRow(row), nil
}
