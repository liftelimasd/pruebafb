// Package firebase is the infrastructure adapter that implements the
// domain.Sender port using Firebase Cloud Messaging (FCM) HTTP v1 API.
package firebase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	domain "github.com/netel/pruebafb/internal/domain/notification"
)

const fcmScope = "https://www.googleapis.com/auth/firebase.messaging"

// FCMClient is the adapter that translates domain Notifications into FCM HTTP calls.
type FCMClient struct {
	projectID       string
	credentialsJSON []byte
	httpClient      *http.Client
}

// NewFCMClient creates an FCMClient from raw service-account JSON credentials.
func NewFCMClient(projectID string, credentialsJSON []byte) (*FCMClient, error) {
	conf, err := google.CredentialsFromJSON(context.Background(), credentialsJSON, fcmScope)
	if err != nil {
		return nil, fmt.Errorf("parsing credentials: %w", err)
	}

	httpClient := oauth2.NewClient(context.Background(), conf.TokenSource)

	return &FCMClient{
		projectID:       projectID,
		credentialsJSON: credentialsJSON,
		httpClient:      httpClient,
	}, nil
}

// Send implements domain.Sender by posting a message to the FCM v1 API.
func (c *FCMClient) Send(ctx context.Context, n *domain.Notification) error {
	url := fmt.Sprintf(
		"https://fcm.googleapis.com/v1/projects/%s/messages:send",
		c.projectID,
	)

	payload := fcmPayload{
		Message: fcmMessage{
			Token: n.Token,
			Notification: fcmNotification{
				Title: n.Title,
				Body:  n.Body,
			},
			Data: n.Data,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshalling FCM payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("creating HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("sending FCM request: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("FCM returned status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// ---------- FCM request structs ----------

type fcmPayload struct {
	Message fcmMessage `json:"message"`
}

type fcmMessage struct {
	Token        string            `json:"token"`
	Notification fcmNotification   `json:"notification"`
	Data         map[string]string `json:"data,omitempty"`
}

type fcmNotification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}
