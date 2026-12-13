package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/esmrzv/microservice-shop/order-service/internal/messaging"
	"github.com/esmrzv/microservice-shop/order-service/internal/models"
	product "github.com/esmrzv/microservice-shop/proto/product"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeProductClient struct {
	getProductFunc func(ctx context.Context, uuid uuid.UUID) (*product.GetProductResponse, error)
}

func (c *fakeProductClient) GetProduct(ctx context.Context, productID uuid.UUID) (*product.GetProductResponse, error) {
	return c.getProductFunc(ctx, productID)
}

type fakeOrderRepository struct {
	createFunc      func(context.Context, *models.Order, []byte) error
	getByIDFunc     func(context.Context, uuid.UUID) (*models.Order, error)
	getByUserIDFunc func(context.Context, uuid.UUID) ([]*models.Order, error)

	createCalled bool
	eventPayload []byte
}
type fakeEventPublisher struct {
	published  int
	routingKey string
	body       []byte
	err        error
}

func (f *fakeEventPublisher) Publish(
	ctx context.Context,
	routingKey string,
	body []byte,
) error {
	f.published++
	f.routingKey = routingKey
	f.body = append([]byte(nil), body...)
	return f.err
}

func (r *fakeOrderRepository) Create(ctx context.Context, order *models.Order, eventPayload []byte) error {
	r.createCalled = true
	r.eventPayload = eventPayload

	return r.createFunc(ctx, order, eventPayload)
}

func (r *fakeOrderRepository) GetByID(ctx context.Context, orderID uuid.UUID) (*models.Order, error) {
	return r.getByIDFunc(ctx, orderID)
}

func (r *fakeOrderRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Order, error) {
	return r.getByUserIDFunc(ctx, userID)
}

func TestOrderService_Create(t *testing.T) {
	userID := uuid.New()
	productID := uuid.New()
	repoErr := errors.New("database error")
	tests := []struct {
		name             string
		quantity         int
		productPrice     float64
		productErr       error
		wantTotal        float64
		wantErr          error
		wantCreateCalled bool
		repoErr          error
		itemsCount       int
	}{
		{
			name:             "success order creation",
			quantity:         2,
			productPrice:     250,
			productErr:       nil,
			wantTotal:        500,
			wantCreateCalled: true,
			repoErr:          nil,
		},
		{
			name:             "invalid quantity",
			quantity:         0,
			productPrice:     250,
			wantErr:          ErrInvalidQuantity,
			wantCreateCalled: false,
			repoErr:          nil,
		},
		{
			name:             "invalid  quantity items > 100",
			itemsCount:       101,
			quantity:         1,
			productPrice:     250,
			wantErr:          ErrTooManyItems,
			wantCreateCalled: false,
		},
		{
			name:             "product not found",
			quantity:         1,
			productPrice:     250,
			productErr:       status.Error(codes.NotFound, "product not found"),
			wantErr:          ErrProductNotFound,
			wantCreateCalled: false,
			repoErr:          nil,
		},
		{
			name :             "product service timeout",
			quantity:         1,
			productPrice:     250,
			productErr:       status.Error(codes.DeadlineExceeded, "product service timeout"),
			wantErr:          ErrProductTimeout,
			wantCreateCalled: false,
			repoErr:          nil,
		},
		{
			name:             "repo error",
			quantity:         1,
			productPrice:     250,
			wantErr:          repoErr,
			repoErr:          repoErr,
			wantCreateCalled: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var savedOrder *models.Order

			orderRepository := &fakeOrderRepository{
				createFunc: func(ctx context.Context, order *models.Order, eventPayload []byte) error {
					if tt.repoErr != nil {
						return tt.repoErr
					}

					savedOrder = order

					return nil
				},
			}

			productClient := &fakeProductClient{
				getProductFunc: func(ctx context.Context, id uuid.UUID) (*product.GetProductResponse, error) {
					if tt.productErr != nil {
						return nil, tt.productErr
					}
					return &product.GetProductResponse{
						Id:    productID.String(),
						Price: tt.productPrice,
					}, nil
				},
			}

			orderService := NewOrderService(orderRepository, productClient)
			itemsCount := tt.itemsCount
			if itemsCount == 0 {
				itemsCount = 1
			}

			items := make([]*models.OrderItem, 0, itemsCount)

			for i := 0; i < itemsCount; i++ {
				items = append(items, &models.OrderItem{
					ProductID: productID,
					Quantity:  tt.quantity,
				})
			}
			order, err := orderService.Create(context.Background(), userID, items)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected: %v, got: %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				if order != nil {
					t.Fatalf("expected nil order, got: %v", order)
				}
				return
			}
			if orderRepository.createCalled != tt.wantCreateCalled {
				t.Fatalf("expected: %v, got: %v", tt.wantCreateCalled, orderRepository.createCalled)
			}

			if tt.wantCreateCalled && len(orderRepository.eventPayload) == 0 {
				t.Fatal("expected event payload to be passed to repository")
			}
			var event messaging.OrderCreatedEvent
			if err := json.Unmarshal(orderRepository.eventPayload, &event); err != nil {
				t.Fatalf("failed to unmarshall event: %v", err)
			}
			if event.OrderID != order.ID {
				t.Errorf("expected order ID %v, got %v", order.ID, event.OrderID)
			}

			if event.UserID != userID {
				t.Errorf("expected user ID %v, got %v", userID, event.UserID)
			}

			if event.Status != order.Status {
				t.Errorf("expected status %q, got %q", order.Status, event.Status)
			}

			if event.TotalPrice != tt.wantTotal {
				t.Errorf("expected total price %v, got %v", tt.wantTotal, event.TotalPrice)
			}
			if len(event.Items) != 1 {
				t.Fatalf("expected 1 event item, got %d", len(event.Items))
			}

			if event.Items[0].ProductID != productID {
				t.Errorf("expected product ID %v, got %v",
					productID, event.Items[0].ProductID)
			}

			if event.Items[0].Quantity != tt.quantity {
				t.Errorf("expected quantity %d, got %d",
					tt.quantity, event.Items[0].Quantity)
			}

			if order == nil {
				t.Fatalf("expected order, got nil")
			}
			if order.TotalPrice != tt.wantTotal {
				t.Fatalf("expected %v, got %v", tt.wantTotal, order.TotalPrice)
			}
			if savedOrder == nil {
				t.Fatalf("expected saved order, got nil")
			}
			if len(savedOrder.Items) != 1 {
				t.Fatalf("expected 1 item, got %d", len(savedOrder.Items))
			}
			item := savedOrder.Items[0]
			if item.ProductID != productID {
				t.Fatalf("expected %v, got %v", productID, item.ProductID)
			}
			if item.Quantity != tt.quantity {
				t.Fatalf("expected %v, got %v", tt.quantity, item.Quantity)
			}
			if item.Price != tt.productPrice {
				t.Fatalf("expected %v, got %v", tt.productPrice, item.Price)
			}

		})
	}

}

func TestOrderService_GetByID(t *testing.T) {
	userID := uuid.New()
	orderID := uuid.New()
	repoErr := errors.New("database error")
	wantOrder := &models.Order{
		ID:     orderID,
		UserID: userID,
		Status: "pending",
	}
	tests := []struct {
		name      string
		repoOrder *models.Order
		repoErr   error
		wantErr   error
	}{
		{
			name:      "success",
			repoOrder: wantOrder,
			repoErr:   nil,
			wantErr:   nil,
		},
		{
			name: "foreign order",
			repoOrder: &models.Order{
				ID:     orderID,
				UserID: uuid.New(),
				Status: "pending",
			},
			wantErr: ErrOrderNotFound,
			repoErr: nil,
		},
		{
			name:    "sql error",
			repoErr: pgx.ErrNoRows,
			wantErr: ErrOrderNotFound,
		},
		{
			name:    "repo error",
			repoErr: repoErr,
			wantErr: repoErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orderRepository := &fakeOrderRepository{
				getByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Order, error) {
					return tt.repoOrder, tt.repoErr
				},
			}
			orderService := NewOrderService(orderRepository, nil)
			order, err := orderService.GetByID(context.Background(), userID, orderID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected: %v, got: %v", tt.wantErr, err)
			}
			if tt.wantErr != nil {
				if order != nil {
					t.Fatalf("expected nil order, got: %v", order)
				}
				return
			}
			if order == nil {
				t.Fatalf("expected order, got nil")
			}
			if order.ID != orderID {
				t.Fatalf("expected %v, got %v", orderID, order.ID)
			}
			if order.UserID != userID {
				t.Fatalf("expected %v, got %v", userID, order.UserID)
			}
		})
	}
}

func TestOrderService_GetByUserID(t *testing.T) {
	userID := uuid.New()
	var gotUserID uuid.UUID
	wantOrders := []*models.Order{
		{
			ID:     uuid.New(),
			UserID: userID,
			Status: "pending",
		},
		{
			ID:     uuid.New(),
			UserID: userID,
			Status: "completed",
		},
	}
	tests := []struct {
		name       string
		repoOrders []*models.Order
		repoErr    error
		wantErr    error
	}{
		{
			name:       "success",
			repoOrders: wantOrders,
			wantErr:    nil,
			repoErr:    nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orderRepository := &fakeOrderRepository{
				getByUserIDFunc: func(ctx context.Context, id uuid.UUID) ([]*models.Order, error) {
					gotUserID = id
					return tt.repoOrders, tt.repoErr
				},
			}
			orderService := NewOrderService(orderRepository, nil)
			orders, err := orderService.GetByUserID(context.Background(), userID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected: %v, got: %v", tt.wantErr, err)
			}
			if tt.wantErr != nil {
				if orders != nil {
					t.Fatalf("expected nil orders, got: %v", orders)
				}
				return
			}
			if len(orders) != len(tt.repoOrders) {
				t.Fatalf("expected %d orders, got %d", len(tt.repoOrders), len(orders))
			}
			for i, order := range orders {
				if order.ID != tt.repoOrders[i].ID {
					t.Fatalf("expected %v, got %v", tt.repoOrders[i].ID, order.ID)
				}
			}
			if orders[0].UserID != userID {
				t.Fatalf("expected %v, got %v", userID, orders[0].UserID)
			}
			if orders[0].Status != "pending" {
				t.Fatalf("expected %v, got %v", "pending", orders[0].Status)
			}
			if orders[1].UserID != userID {
				t.Fatalf("expected %v, got %v", userID, orders[1].UserID)
			}
			if orders[1].Status != "completed" {
				t.Fatalf("expected %v, got %v", "completed", orders[1].Status)
			}
			if gotUserID != userID {
				t.Fatalf("expected %v, got %v", gotUserID, userID)
			}
		})
	}
}
