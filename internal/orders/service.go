package orders

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	repo "github.com/taunyo/learning_go/internal/adapters/postgresql/sqlc"
)

var (
	ErrProductNotFound = errors.New("Product not found")
	ErrProductNoStock  = errors.New("Product has not enought stock")
)

type Service interface {
	PlaceOrder(ctx context.Context, tempOrder CreateOrderParams) (repo.Order, error)
}

type svc struct {
	repo *repo.Queries
	db   *pgx.Conn
}

func NewService(repo *repo.Queries, db *pgx.Conn) Service {
	return &svc{
		repo: repo,
		db:   db,
	}
}

func (s *svc) PlaceOrder(ctx context.Context, tempOrder CreateOrderParams) (repo.Order, error) {
	if tempOrder.CustomerID == 0 {
		return repo.Order{}, fmt.Errorf("Customer ID is required")
	}

	if len(tempOrder.Items) == 0 {
		return repo.Order{}, fmt.Errorf("At least one item is required")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.Order{}, err
	}
	defer tx.Rollback(ctx)
	qtx := s.repo.WithTx(tx)

	order, err := qtx.CreateOrder(ctx, tempOrder.CustomerID)
	if err != nil {
		return repo.Order{}, err
	}

	for _, item := range tempOrder.Items {
		products, err := qtx.FindProductByIDForUpdate(ctx, item.ProductId)
		if err != nil {
			return repo.Order{}, ErrProductNotFound
		}

		if products.Quantity < item.Quantity {
			return repo.Order{}, ErrProductNoStock
		}

		// update stock in the database
		newQuantity := products.Quantity - item.Quantity
		newParams := repo.UpdateProductQuantityParams{Quantity: newQuantity, ID: item.ProductId}
		err = qtx.UpdateProductQuantity(ctx, newParams)
		if err != nil {
			return repo.Order{}, err
		}

		// create order item
		_, err = qtx.CreateOrderItem(ctx, repo.CreateOrderItemParams{
			OrderID:    order.ID,
			ProductID:  item.ProductId,
			Quantity:   item.Quantity,
			PriceCents: products.PriceInCents,
		})
		if err != nil {
			return repo.Order{}, err
		}
	}
	tx.Commit(ctx)

	return order, nil
}
