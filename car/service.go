package car

import "context"

// Service coordinates the car use cases without depending on a transport or
// persistence implementation.
type Service struct {
	repository Repository
}

// NewService returns a car service backed by the given repository.
func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

// Create validates and creates a car through the repository.
func (s *Service) Create(ctx context.Context, value Car) (Car, error) {
	if err := value.Validate(); err != nil {
		return Car{}, err
	}
	return s.repository.Create(ctx, value)
}

// Get retrieves a car by identifier through the repository.
func (s *Service) Get(ctx context.Context, id string) (Car, error) {
	return s.repository.Get(ctx, id)
}

// List retrieves all cars through the repository.
func (s *Service) List(ctx context.Context) ([]Car, error) {
	return s.repository.List(ctx)
}

// Update validates and updates a car through the repository.
func (s *Service) Update(ctx context.Context, id string, value Car) (Car, error) {
	if err := value.Validate(); err != nil {
		return Car{}, err
	}
	return s.repository.Update(ctx, id, value)
}

// Delete removes a car through the repository.
func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repository.Delete(ctx, id)
}
