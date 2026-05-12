package notification

import "context"

// Sender is the port (interface) that the domain exposes.
// Any infrastructure adapter (Firebase, APNS, etc.) must implement it.
type Sender interface {
	Send(ctx context.Context, n *Notification) error
}
