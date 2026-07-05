package product_client

import (
	"errors"
)

var ErrInsufficientStock = errors.New("insufficient stock")

type Client interface {
	
}
