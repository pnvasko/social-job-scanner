package estimator

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

func notExistingUsernames(ctx context.Context, db *sql.DB, usernames []string) ([]string, error) {
	if len(usernames) == 0 {
		return nil, nil
	}

	placeholders := make([]string, len(usernames))
	args := make([]any, len(usernames))
	for i, u := range usernames {
		placeholders[i] = "?"
		args[i] = strings.ToLower(u)
	}

	query := fmt.Sprintf(
		"SELECT username FROM peers WHERE username != '' AND LOWER(username) IN (%s);",
		strings.Join(placeholders, ","),
	)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("validate peer usernames: %w", err)
	}
	defer rows.Close()

	found := map[string]struct{}{}
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, fmt.Errorf("scan peer username: %w", err)
		}
		if _, ok := found[u]; !ok {
			found[u] = struct{}{}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate peer usernames: %w", err)
	}

	var validUsername []string
	for _, u := range usernames {
		if _, ok := found[u]; !ok {
			validUsername = append(validUsername, u)
		}
	}
	return validUsername, nil
}
