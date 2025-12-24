package qotd

import (
	"context"
	"database/sql"
	"math/rand"
)

type Service struct {
	db *sql.DB
}

func New(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) GetQuote(ctx context.Context, author string) (string, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT quote FROM quotes WHERE ($1 = '' OR author = $1)`,
		author,
	)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	var quotes []string
	for rows.Next() {
		var q string
		rows.Scan(&q)
		quotes = append(quotes, q)
	}

	if len(quotes) == 0 {
		return "", sql.ErrNoRows
	}
	return quotes[rand.Intn(len(quotes))], nil
}
