package http

import (
	"errors"
	"net/http"

	"github.com/esmrzv/microservice-shop/order-service/internal/service"
)

func GetErrors(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidQuantity):
		http.Error(w, "Invalid Quantity", http.StatusBadRequest)
	case errors.Is(err, service.ErrTooManyItems):
		http.Error(w, "Too many items", http.StatusBadRequest)
	case errors.Is(err, service.ErrProductNotFound):
		http.Error(w, "Product not found", http.StatusNotFound)
	case errors.Is(err, service.ErrOrderNotFound):
		http.Error(w, "Order not found", http.StatusNotFound)
	case errors.Is(err, service.ErrProductTimeout):
		http.Error(w, "Product timeout", http.StatusGatewayTimeout)
	default:
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
