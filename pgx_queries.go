package main

import (
	"context"
	"fmt"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPgxPool создаёт pgxpool с otelpgx трейсером
func NewPgxPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	// Одна строка — QueryTracer, BatchTracer, CopyFromTracer готовы
	config.ConnConfig.Tracer = otelpgx.NewTracer()

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("new pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}

	return pool, nil
}

// pgxQuery1_Insert — INSERT через pgx напрямую
func pgxQuery1_Insert(ctx context.Context, pool *pgxpool.Pool) error {
	fmt.Println("\n>>> pgx Query 1: INSERT")
	ctx, span := StartSpan(ctx, "handler.pgx.CreateUser")
	defer span.End()

	_, err := pool.Exec(ctx,
		"INSERT INTO users (name, email) VALUES ($1, $2)",
		"Dave", "dave@example.com",
	)
	return err
}

// pgxQuery2_Select — SELECT через pgx
func pgxQuery2_Select(ctx context.Context, pool *pgxpool.Pool) error {
	fmt.Println("\n>>> pgx Query 2: SELECT")
	ctx, span := StartSpan(ctx, "handler.pgx.ListUsers")
	defer span.End()

	rows, err := pool.Query(ctx, "SELECT id, name, email FROM users ORDER BY id")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var name, email string
		if err := rows.Scan(&id, &name, &email); err != nil {
			return err
		}
	}
	return rows.Err()
}

// pgxQuery3_Batch — Batch запрос
// otelsql это не видит — database/sql не знает про Batch протокол pgx
// otelpgx видит SendBatch как единицу + каждый запрос внутри
func pgxQuery3_Batch(ctx context.Context, pool *pgxpool.Pool) error {
	fmt.Println("\n>>> pgx Query 3: Batch (3 INSERT за 1 roundtrip)")
	fmt.Println("    otelsql это не видит — database/sql не знает про Batch протокол.")
	fmt.Println("    otelpgx видит SendBatch как единицу + каждый запрос внутри.")
	ctx, span := StartSpan(ctx, "handler.pgx.BatchInsert")
	defer span.End()

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire: %w", err)
	}
	defer conn.Release()

	batch := &pgx.Batch{}
	batch.Queue("INSERT INTO users (name, email) VALUES ($1, $2)", "Eve", "eve@example.com")
	batch.Queue("INSERT INTO users (name, email) VALUES ($1, $2)", "Frank", "frank@example.com")
	batch.Queue("INSERT INTO users (name, email) VALUES ($1, $2)", "Grace", "grace@example.com")

	results := conn.SendBatch(ctx, batch)
	defer results.Close()

	for i := 0; i < 3; i++ {
		if _, err := results.Exec(); err != nil {
			return fmt.Errorf("batch exec %d: %w", i, err)
		}
	}

	return nil
}

// pgxQuery4_Transaction — транзакция через pgx
func pgxQuery4_Transaction(ctx context.Context, pool *pgxpool.Pool) error {
	fmt.Println("\n>>> pgx Query 4: Транзакция")
	ctx, span := StartSpan(ctx, "handler.pgx.Transaction")
	defer span.End()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx,
		"UPDATE users SET name = $1 WHERE email = $2",
		"Dave Updated", "dave@example.com",
	)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}

	return tx.Commit(ctx)
}

// RunPgxDemo запускает все pgx запросы
func RunPgxDemo(ctx context.Context, dsn string) error {
	fmt.Println("\n═══════════════════════════════════════")
	fmt.Println("ЧАСТЬ 2: pgx + otelpgx")
	fmt.Println("Подключаемся через pgxpool с otelpgx.NewTracer()")
	fmt.Println("Batch виден — pgx работает напрямую с протоколом PostgreSQL.")
	fmt.Println("═══════════════════════════════════════")

	pool, err := NewPgxPool(ctx, dsn)
	if err != nil {
		return fmt.Errorf("new pgx pool: %w", err)
	}
	defer pool.Close()

	queries := []struct {
		name string
		fn   func(context.Context, *pgxpool.Pool) error
	}{
		{"Insert", pgxQuery1_Insert},
		{"Select", pgxQuery2_Select},
		{"Batch", pgxQuery3_Batch},
		{"Transaction", pgxQuery4_Transaction},
	}

	for _, q := range queries {
		if err := q.fn(ctx, pool); err != nil {
			fmt.Printf("pgx query %s error: %v\n", q.name, err)
		}
	}

	return nil
}
