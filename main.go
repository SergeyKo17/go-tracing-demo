package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

func main() {
	ctx := context.Background()

	// 1. TracerProvider с SimpleSpanProcessor — печатает spans сразу
	tp, err := NewTracerProvider()
	if err != nil {
		log.Fatalf("tracer provider: %v", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if err := tp.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown tracer: %v", err)
		}
	}()

	// 2. Поднимаем PostgreSQL через testcontainers
	fmt.Println("Поднимаем PostgreSQL через testcontainers...")
	pgContainer, dsn, err := NewPostgresContainer(ctx)
	if err != nil {
		log.Fatalf("postgres container: %v", err)
	}
	defer func() {
		if err := pgContainer.Terminate(ctx); err != nil {
			log.Printf("terminate container: %v", err)
		}
	}()
	fmt.Println("PostgreSQL готов.")

	// 3. Создаём схему через обычный sqlx (без трейсинга)
	plainDB, err := NewDB(ctx, dsn)
	if err != nil {
		log.Fatalf("new db: %v", err)
	}
	defer plainDB.Close()

	if err := setupSchema(ctx, plainDB); err != nil {
		log.Fatalf("setup schema: %v", err)
	}

	// ── ЧАСТЬ 1: sqlx + otelsql ──────────────────────────────────
	fmt.Println("\n═══════════════════════════════════════")
	fmt.Println("ЧАСТЬ 1: sqlx + otelsql")
	fmt.Println("Spans создаются автоматически для Query/Exec.")
	fmt.Println("Batch недоступен — database/sql не знает про протокол pgx.")
	fmt.Println("═══════════════════════════════════════")

	queries := []struct {
		name string
		fn   func(context.Context, *DB) error
	}{
		{"Insert", query1_Insert},
		{"InsertNamed", query2_InsertNamed},
		{"Select", query3_Select},
		{"Get", query4_Get},
		{"Update", query5_Update},
		{"Transaction", query6_Transaction},
		{"QueryRow", query7_QueryRow},
		{"ErrorQuery", query8_ErrorQuery},
		{"Delete", query9_Delete},
	}

	for _, q := range queries {
		if err := q.fn(ctx, plainDB); err != nil {
			log.Printf("sqlx query %s: %v", q.name, err)
		}
	}

	// ── ЧАСТЬ 2: pgx + otelpgx ───────────────────────────────────
	if err := RunPgxDemo(ctx, dsn); err != nil {
		log.Printf("pgx demo: %v", err)
	}
}
