package order

import "errors"

var ErrOrderNotFound = errors.New("Order not found.")

type Repository interface {
	FindByID(id int) (*Order, error)
	Save(order *Order) error
}
