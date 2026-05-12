// Package notification contains the core domain entities and value objects
// for the push notification bounded context.
package notification

import "errors"

// Notification represents the domain entity for a push notification.
type Notification struct {
	Token string
	Title string
	Body  string
	Data  map[string]string
}

// NewNotification creates a validated Notification entity.
func NewNotification(token, title, body string, data map[string]string) (*Notification, error) {
	if token == "" {
		return nil, errors.New("device token is required")
	}
	if title == "" {
		return nil, errors.New("notification title is required")
	}
	if body == "" {
		return nil, errors.New("notification body is required")
	}

	if data == nil {
		data = map[string]string{}
	}

	return &Notification{
		Token: token,
		Title: title,
		Body:  body,
		Data:  data,
	}, nil
}
