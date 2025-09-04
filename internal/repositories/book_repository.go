package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/siddiq24/Day-Two-Intermediate/internal/models"
)

func UpdateBook(ctx context.Context, db *pgxpool.Pool, id string, body map[string]interface{}) (*models.Book, error) {
	setClauses := []string{}
	values := []any{}
	i := 1

	for key, val := range body {
		setClauses = append(setClauses, fmt.Sprintf("%s=$%d", key, i))
		values = append(values, val)
		i++
	}

	if len(setClauses) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	sql := fmt.Sprintf("UPDATE buku SET %s WHERE id=$%d RETURNING id, judul",
		strings.Join(setClauses, ", "), i)
	values = append(values, id)

	var updated models.Book
	if err := db.QueryRow(ctx, sql, values...).Scan(&updated.Id, &updated.Judul); err != nil {
		return nil, err
	}

	return &updated, nil
}
