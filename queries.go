package main

import (
	"context"
	"fmt"
	"time"
)

// User модель для демонстрации
type User struct {
	ID        int       `db:"id"`
	Name      string    `db:"name"`
	Email     string    `db:"email"`
	CreatedAt time.Time `db:"created_at"`
}

// setupSchema создаёт таблицу users
func setupSchema(ctx context.Context, db *DB) error {
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id         SERIAL PRIMARY KEY,
			name       TEXT NOT NULL,
			email      TEXT UNIQUE NOT NULL,
			created_at TIMESTAMP DEFAULT NOW()
		)
	`)
	return err
}

// query1_Insert — простой INSERT
func query1_Insert(ctx context.Context, db *DB) error {
	fmt.Println("\n>>> Query 1: INSERT одного пользователя")
	ctx, span := StartSpan(ctx, "handler.CreateUser")
	defer span.End()

	_, err := db.ExecContext(ctx,
		"INSERT INTO users (name, email) VALUES ($1, $2)",
		"Alice", "alice@example.com",
	)
	return err
}

// query2_InsertNamed — INSERT через sqlx NamedExec
func query2_InsertNamed(ctx context.Context, db *DB) error {
	fmt.Println("\n>>> Query 2: INSERT через NamedExec")
	ctx, span := StartSpan(ctx, "handler.CreateUserNamed")
	defer span.End()

	user := User{Name: "Bob", Email: "bob@example.com"}
	_, err := db.NamedExecContext(ctx,
		"INSERT INTO users (name, email) VALUES (:name, :email)",
		user,
	)
	return err
}

// query3_Select — SELECT всех через sqlx Select
func query3_Select(ctx context.Context, db *DB) error {
	fmt.Println("\n>>> Query 3: SELECT всех пользователей")
	ctx, span := StartSpan(ctx, "handler.ListUsers")
	defer span.End()

	var users []User
	return db.SelectContext(ctx, &users, "SELECT * FROM users ORDER BY id")
}

// query4_Get — SELECT одного через sqlx Get
func query4_Get(ctx context.Context, db *DB) error {
	fmt.Println("\n>>> Query 4: SELECT одного через Get")
	ctx, span := StartSpan(ctx, "handler.GetUser")
	defer span.End()

	var user User
	return db.GetContext(ctx, &user,
		"SELECT * FROM users WHERE email = $1",
		"alice@example.com",
	)
}

// query5_Update — UPDATE
func query5_Update(ctx context.Context, db *DB) error {
	fmt.Println("\n>>> Query 5: UPDATE")
	ctx, span := StartSpan(ctx, "handler.UpdateUser")
	defer span.End()

	_, err := db.ExecContext(ctx,
		"UPDATE users SET name = $1 WHERE email = $2",
		"Alice Updated", "alice@example.com",
	)
	return err
}

// query6_Transaction — транзакция с двумя запросами
// Декоратор видел бы одно число на весь метод.
// otelsql видит каждый запрос внутри транзакции отдельно.
func query6_Transaction(ctx context.Context, db *DB) error {
	fmt.Println("\n>>> Query 6: Транзакция (INSERT + UPDATE)")
	fmt.Println("    Декоратор видел бы одно число на весь метод.")
	fmt.Println("    otelsql видит каждый запрос внутри транзакции.")
	ctx, span := StartSpan(ctx, "handler.TransactionDemo")
	defer span.End()

	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx,
		"INSERT INTO users (name, email) VALUES ($1, $2)",
		"Charlie", "charlie@example.com",
	)
	if err != nil {
		return fmt.Errorf("insert in tx: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		"UPDATE users SET name = $1 WHERE email = $2",
		"Charlie Updated", "charlie@example.com",
	)
	if err != nil {
		return fmt.Errorf("update in tx: %w", err)
	}

	return tx.Commit()
}

// query7_QueryRow — COUNT через QueryRow
func query7_QueryRow(ctx context.Context, db *DB) error {
	fmt.Println("\n>>> Query 7: QueryRow — COUNT")
	ctx, span := StartSpan(ctx, "handler.CountUsers")
	defer span.End()

	var count int
	return db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&count)
}

// query8_ErrorQuery — запрос с ошибкой
// Показывает как otelsql записывает ошибку в span
func query8_ErrorQuery(ctx context.Context, db *DB) error {
	fmt.Println("\n>>> Query 8: Запрос с ошибкой (несуществующая таблица)")
	fmt.Println("    Смотрите атрибут Error в span.")
	ctx, span := StartSpan(ctx, "handler.BrokenQuery")
	defer span.End()

	_, err := db.ExecContext(ctx, "SELECT * FROM non_existent_table")
	if err != nil {
		fmt.Printf("    Ожидаемая ошибка: %v\n", err)
		return nil
	}
	return nil
}

// query9_Delete — DELETE
func query9_Delete(ctx context.Context, db *DB) error {
	fmt.Println("\n>>> Query 9: DELETE")
	ctx, span := StartSpan(ctx, "handler.DeleteUser")
	defer span.End()

	_, err := db.ExecContext(ctx,
		"DELETE FROM users WHERE email = $1",
		"bob@example.com",
	)
	return err
}
