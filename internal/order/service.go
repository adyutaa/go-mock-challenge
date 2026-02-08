package order

type Service struct {
	repo    Repository
	payment PaymentProcessor
}

func NewService(repo Repository, payment PaymentProcessor) *Service {
	return &Service{
		repo:    repo,
		payment: payment,
	}
}

func (s *Service) CancelOrder(orderID int) error {
	order, err := s.repo.FindByID(orderID)

	if err != nil {
		return err
	}

	if order.Status == StatusPaid {
		if err := s.payment.Refund(order.ID, order.Amount); err != nil {
			return err
		}
	}

	if err := order.Cancel(); err != nil {
		return err
	}

	return s.repo.Save(order)

}
