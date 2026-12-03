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
	ctx                 context.Context
)

func TestMain(m *testing.M) {

	ctx = context.Background()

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

func TestGetProducts(t *testing.T) {
	test_data := map[string]struct {
		result any
	}{
		"should PASS return the products in the database": {
			result: 4,
		},
	}

	for name, tc := range test_data {
		t.Run(name, func(t *testing.T) {
			value, _ := productsTestService.ListProducts(ctx)
			if len(value) != tc.result {
				t.Errorf("test fail expected %v got %v instead", tc.result, value)
			}
		})
	}
}
