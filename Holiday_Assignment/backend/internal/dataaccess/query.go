package dataaccess

import (
	"context"
	"fmt"
)

// QueryAll executes a query and maps its rows into a non-nil result slice.
func QueryAll[E, D any](
	ctx context.Context,
	query func(context.Context) ([]E, error),
	mapRow func(E) D,
) ([]D, error) {
	rows, err := query(ctx)
	if err != nil {
		return nil, fmt.Errorf("query rows: %w", err)
	}

	result := make([]D, 0, len(rows))
	for _, row := range rows {
		result = append(result, mapRow(row))
	}
	return result, nil
}

// QueryOne executes a single-row query and preserves errors before mapping.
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
