package database

import (
    "context"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
)

func ConnectPostgres() *pgxpool.Pool {

    connString := fmt.Sprintf(
        "host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
        os.Getenv("DB_HOST"),
        os.Getenv("DB_PORT"),
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASSWORD"),
        os.Getenv("DB_NAME"),
        os.Getenv("DB_SSLMODE"),
    )

    config, err := pgxpool.ParseConfig(connString)
    if err != nil {
        log.Fatal("Unable to parse database config:", err)
    }

    config.MaxConns = 10
    config.MinConns = 2

    db, err := pgxpool.NewWithConfig(
        context.Background(),
        config,
    )

    if err != nil {
        log.Fatal("Unable to connect to database:", err)
    }

    ctx, cancel := context.WithTimeout(
        context.Background(),
        5*time.Second,
    )
    defer cancel()

    if err := db.Ping(ctx); err != nil {
        db.Close()
        log.Fatal("Database ping failed:", err)
    }

    log.Println("PostgreSQL connected successfully!")

    return db
}