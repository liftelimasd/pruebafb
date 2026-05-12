// Package notification (application layer) contains the use cases
// that orchestrate the domain logic without knowing infrastructure details.
package notification

import (
	"context"
	"fmt"

	domain "github.com/netel/pruebafb/internal/domain/notification"
)

// SendRequest is the input DTO for the SendNotification use case.
type SendRequest struct {
	Token string
	Title string
	Body  string
	Data  map[string]string
}

// Service holds the application use cases.
type Service struct {
	sender domain.Sender
}

// NewService creates a new notification Service injecting the Sender port.
func NewService(sender domain.Sender) *Service {
	return &Service{sender: sender}
}

// Send validates the input, builds the domain entity and delegates
// the actual sending to the infrastructure adapter.
func (s *Service) Send(ctx context.Context, req SendRequest) error {
	n, err := domain.NewNotification(req.Token, req.Title, req.Body, req.Data)
	if err != nil {
		return fmt.Errorf("invalid notification: %w", err)
	}

	if err := s.sender.Send(ctx, n); err != nil {
		return fmt.Errorf("failed to send notification: %w", err)
	}

	return nil
}
