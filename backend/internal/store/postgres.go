package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"pulsedesk/backend/internal/tickets"
)

var ErrNotFound = errors.New("ticket not found")

type Postgres struct{ db *sql.DB }

func Open(ctx context.Context, databaseURL string) (*Postgres, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(12)
	db.SetMaxIdleConns(4)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return &Postgres{db: db}, nil
}

func (p *Postgres) Close() error                     { return p.db.Close() }
func (p *Postgres) Health(ctx context.Context) error { return p.db.PingContext(ctx) }

const columns = `id, company, subject, message, channel, category, priority, sentiment, status, confidence, reason, draft, analysis_source, created_at, updated_at`

func (p *Postgres) List(ctx context.Context, filter tickets.Filter) ([]tickets.Ticket, error) {
	query := `SELECT ` + columns + ` FROM tickets`
	var clauses []string
	var args []any
	add := func(column, value string) {
		if value != "" {
			args = append(args, value)
			clauses = append(clauses, fmt.Sprintf("%s = $%d", column, len(args)))
		}
	}
	add("category", filter.Category)
	add("priority", filter.Priority)
	add("status", filter.Status)
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += ` ORDER BY CASE priority WHEN 'Urgent' THEN 1 WHEN 'High' THEN 2 WHEN 'Medium' THEN 3 ELSE 4 END, created_at DESC LIMIT 200`

	rows, err := p.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]tickets.Ticket, 0)
	for rows.Next() {
		ticket, err := scan(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, ticket)
	}
	return result, rows.Err()
}

func (p *Postgres) Create(ctx context.Context, ticket tickets.Ticket) (tickets.Ticket, error) {
	row := p.db.QueryRowContext(ctx, `
		INSERT INTO tickets (`+columns+`)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		RETURNING `+columns,
		ticket.ID, ticket.Company, ticket.Subject, ticket.Message, ticket.Channel, ticket.Category, ticket.Priority,
		ticket.Sentiment, ticket.Status, ticket.Confidence, ticket.Reason, ticket.Draft, ticket.AnalysisSource, ticket.CreatedAt, ticket.UpdatedAt,
	)
	return scan(row)
}

func (p *Postgres) Update(ctx context.Context, id string, input tickets.PatchInput) (tickets.Ticket, error) {
	var sets []string
	var args []any
	add := func(column string, value *string) {
		if value != nil {
			args = append(args, *value)
			sets = append(sets, fmt.Sprintf("%s = $%d", column, len(args)))
		}
	}
	add("category", input.Category)
	add("priority", input.Priority)
	add("sentiment", input.Sentiment)
	add("status", input.Status)
	add("draft", input.Draft)
	if len(sets) == 0 {
		return tickets.Ticket{}, errors.New("no fields to update")
	}
	args = append(args, id)
	query := `UPDATE tickets SET ` + strings.Join(sets, ", ") + `, updated_at = NOW() WHERE id = $` + fmt.Sprint(len(args)) + ` RETURNING ` + columns
	ticket, err := scan(p.db.QueryRowContext(ctx, query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return tickets.Ticket{}, ErrNotFound
	}
	return ticket, err
}

type scanner interface{ Scan(...any) error }

func scan(row scanner) (tickets.Ticket, error) {
	var ticket tickets.Ticket
	err := row.Scan(&ticket.ID, &ticket.Company, &ticket.Subject, &ticket.Message, &ticket.Channel, &ticket.Category, &ticket.Priority, &ticket.Sentiment, &ticket.Status, &ticket.Confidence, &ticket.Reason, &ticket.Draft, &ticket.AnalysisSource, &ticket.CreatedAt, &ticket.UpdatedAt)
	return ticket, err
}
