package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/biteminds/msg-meta-conn/internal/models"
)

// MessageRepository define la interfaz para el repositorio de mensajes
type MessageRepository interface {
	Create(ctx context.Context, m models.Message) (models.Message, error)
}

// messageRepository is a concrete implementation of MessageRepository
type messageRepository struct {
	apiURL   string
	apiToken string
}

func (r *messageRepository) Create(ctx context.Context, m models.Message) (models.Message, error) {
	apiURL := strings.TrimSpace(r.apiURL)
	if apiURL == "" {
		return m, fmt.Errorf("API URL is empty")
	}

	apiURL = strings.Trim(apiURL, `"'`)

	if !strings.HasPrefix(apiURL, "http://") && !strings.HasPrefix(apiURL, "https://") {
		apiURL = "https://" + apiURL
	}

	// Validate URL
	_, err := url.Parse(apiURL)
	if err != nil {
		return m, fmt.Errorf("invalid API URL format: %w", err)
	}

	//delete
	log.Printf("Message: %+v", m)

	jsonData, err := json.Marshal(m)
	if err != nil {
		return m, fmt.Errorf("error serializing message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return m, fmt.Errorf("error creating request: %w", err)
	}

	// headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", r.apiToken))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return m, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return m, fmt.Errorf("error reading response: %w", err)
	}

	// Verify status code
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("API request failed with status %d: %s", resp.StatusCode, string(body))
		return m, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	log.Printf("Response: %+v", string(body))

	return m, nil
}

func NewMessageRepository(apiURL, apiToken string) MessageRepository {
	return &messageRepository{
		apiURL:   apiURL,
		apiToken: apiToken,
	}
}
