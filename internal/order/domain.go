package order

import "fmt"

type Status string

const (
	StatusCreated  Status = "CREATED"
	StatusPaid     Status = "PAID"
	StatusCanceled Status = "CANCELED"
	StatusRefunded Status = "REFUNDED"
)

type Order struct {
	ID     int
	Status Status
	Amount int64
}

func NewOrder(id int, Amount int) *Order {
	return &Order{
		ID:     id,
		Amount: int64(Amount),
		Status: StatusCreated,
	}
}

func (o *Order) Cancel() error {
	if !o.CanBeCancelled() {
		return fmt.Errorf("Cannot be canceled becase the status is already paid or created.")
	}

	o.Status = StatusCanceled
	return nil

}

func (o *Order) CanBeCancelled() bool {
	return o.Status == StatusCreated || o.Status == StatusPaid
}
