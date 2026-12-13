package http

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/esmrzv/microservice-shop/order-service/internal/service"
)

func TestGetErrors(t *testing.T) {
	tests := []struct {
		name           string
		err            error
		wantStatusCode int
	}{
		{
			name:           "invalid quantity",
			err:            service.ErrInvalidQuantity,
			wantStatusCode: http.StatusBadRequest,
		},
		{
			name:           "product not found",
			err:            service.ErrProductNotFound,
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "too many items",
			err:            fmt.Errorf("create order: %w", service.ErrTooManyItems),
			wantStatusCode: http.StatusBadRequest,
		},
		{
			name:           "order not found",
			err:            service.ErrOrderNotFound,
			wantStatusCode: http.StatusNotFound,
		},
		{
			name:           "internal server error",
			err:            errors.New("unexpected error"),
			wantStatusCode: http.StatusInternalServerError,
		},
		{
			name: 		 "product service timeout",
			err :  		service.ErrProductTimeout,
			wantStatusCode: http.StatusGatewayTimeout,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			GetErrors(w, tt.err)

			if w.Code != tt.wantStatusCode {
				t.Errorf("GetErrors() code = %v, want %v", w.Code, tt.wantStatusCode)
			}
		})
	}
}
