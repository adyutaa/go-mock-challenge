package order

type PaymentProcessor interface {
	Refund(orderID int, amount int64) error
}
