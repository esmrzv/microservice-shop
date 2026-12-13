package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/esmrzv/microservice-shop/proto/product"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type fakeProductClient struct {
	product.ProductServiceClient
	getProductFunc func(ctx context.Context, req *product.GetProductRequest) (*product.GetProductResponse, error)
}

func (f *fakeProductClient) GetProduct(ctx context.Context, req *product.GetProductRequest, opts ...grpc.CallOption) (*product.GetProductResponse, error) {

	return f.getProductFunc(ctx, req)
}

func TestGetProduct_SetsDeadline(t *testing.T) {
	fakeClient := &fakeProductClient{
		getProductFunc: func(ctx context.Context, req *product.GetProductRequest) (*product.GetProductResponse, error) {
			deadline, ok := ctx.Deadline()
			if !ok {
				t.Fatal("Expected context to have a deadline")
			}
			untilDeadline := time.Until(deadline)
			if untilDeadline <= 0 || untilDeadline > getProductTimeout {
				t.Errorf("Expected deadline to be within %v, got %v", getProductTimeout, untilDeadline)
			}
			return &product.GetProductResponse{}, nil
		},
	}
	client := NewProductClient(fakeClient)

	_, err := client.GetProduct(context.Background(), uuid.New())
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
}
