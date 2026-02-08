package order

import "testing"

type fakeRepo struct {
	order *Order
	err   error
	saved bool
}

type fakePayment struct {
	refunded bool
	err      error
}

func (f *fakeRepo) FindByID(id int) (*Order, error) {
	if f.err != nil {
		return nil, f.err
	}

	if f.order == nil {
		return nil, ErrOrderNotFound
	}

	return f.order, nil
}

func (f *fakeRepo) Save(order *Order) error {
	f.saved = true
	f.order = order
	return nil
}

func (f *fakePayment) Refund(OrderID int, amount int64) error {
	if f.err != nil {
		return f.err
	}

	f.refunded = true
	return nil
}

func TestCancelOrder_UnpaidOrder(t *testing.T) {
	order := NewOrder(1, 1000)

	repo := &fakeRepo{order: order}
	payment := &fakePayment{}

	service := NewService(repo, payment)

	err := service.CancelOrder(order.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if order.Status != StatusCanceled {
		t.Errorf("expected status CANCELLED, got %s", order.Status)
	}

	if payment.refunded {
		t.Errorf("refund should not be triggered for unpaid order")
	}

	if !repo.saved {
		t.Errorf("order should be saved")
	}
}

func TestCancelOrder_PaidOrder_WithRefund(t *testing.T) {
	order := NewOrder(2, 2000)
	order.Status = StatusPaid

	repo := &fakeRepo{order: order}
	payment := &fakePayment{}

	service := NewService(repo, payment)

	err := service.CancelOrder(order.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !payment.refunded {
		t.Errorf("expected refund to be triggered")
	}

	if order.Status != StatusCanceled {
		t.Errorf("expected status CANCELLED, got %s", order.Status)
	}
}

func TestCancelOrder_RefundFailure(t *testing.T) {
	order := NewOrder(3, 3000)
	order.Status = StatusPaid

	repo := &fakeRepo{order: order}
	payment := &fakePayment{
		err: ErrOrderNotFound, // simulate failure
	}

	service := NewService(repo, payment)

	err := service.CancelOrder(order.ID)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if repo.saved {
		t.Errorf("order should not be saved when refund fails")
	}
}
