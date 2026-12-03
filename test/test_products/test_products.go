package test

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	repo "github.com/taunyo/learning_go/internal/adapters/postgresql/sqlc"
	"github.com/taunyo/learning_go/internal/env"
	"github.com/taunyo/learning_go/internal/products"
)

var (
	productsTestService products.Service
)

func TestMain(m *testing.M) {

	ctx := context.Background()

	// database
	dsn := env.GetString("GOOSE_DBSTRING", "")
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("could not connect %v", err)
	}
	defer conn.Close(ctx)

	productsTestService = products.NewService(repo.New(conn))

	code := m.Run()
	os.Exit(code)
}
