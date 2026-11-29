package restaurant

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// PostgresRepository stores restaurants in PostgreSQL.
type PostgresRepository struct { db *sql.DB }

func NewPostgresRepository() (*PostgresRepository, error) {
	host := envOr("DB_HOST", "db")
	port := envOr("DB_PORT", "5432")
	user := envOr("DB_USER", "postgres")
	password := os.Getenv("DB_PASSWORD")
	name := envOr("DB_NAME", "restaurants")
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", host, port, user, password, name)

	db, err := sql.Open("pgx", dsn)
	if err != nil { return nil, err }
	db.SetMaxOpenConns(10)
	db.SetConnMaxLifetime(5*time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for {
		if err = db.PingContext(ctx); err == nil { break }
		if ctx.Err() != nil { _ = db.Close(); return nil, fmt.Errorf("ping PostgreSQL: %w", err) }
		time.Sleep(time.Second)
	}
	_, err = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS restaurants (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		address TEXT NOT NULL,
		rating REAL NOT NULL CHECK (rating >= 0 AND rating <= 5),
		is_open BOOLEAN NOT NULL
	)`)
	if err != nil { _ = db.Close(); return nil, err }
	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) Ping(ctx context.Context) error { return r.db.PingContext(ctx) }
func (r *PostgresRepository) Close() error { return r.db.Close() }

func (r *PostgresRepository) Create(ctx context.Context, item Restaurant) (string, error) {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO restaurants(id,name,address,rating,is_open) VALUES($1,$2,$3,$4,$5)",
		item.ID, item.Name, item.Address, item.Rating, item.Open)
	if err != nil { return "", err }
	return item.ID, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (Restaurant, error) {
	var item Restaurant
	err := r.db.QueryRowContext(ctx,
		"SELECT id,name,address,rating,is_open FROM restaurants WHERE id=$1", id).
		Scan(&item.ID, &item.Name, &item.Address, &item.Rating, &item.Open)
	if err == sql.ErrNoRows { return Restaurant{}, ErrNotFound }
	return item, err
}

func (r *PostgresRepository) ChangeRating(ctx context.Context, id string, rating float32) error {
	result, err := r.db.ExecContext(ctx, "UPDATE restaurants SET rating=$1 WHERE id=$2", rating, id)
	if err != nil { return err }
	n, err := result.RowsAffected()
	if err == nil && n == 0 { return ErrNotFound }
	return err
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" { return value }
	return fallback
}
