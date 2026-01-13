package alerter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const (
	defaultBufferSize = 1000
	defaultTimeout    = 10 * time.Second
	telegramApiUrl    = "https://api.telegram.org/bot%s/sendMessage"
)

// TelegramPayload represents the structure of the message sent to Telegram API.
type TelegramPayload struct {
	ChatID string `json:"chat_id"`
	Text   string `json:"text"`
}

// AlertManager handles asynchronous log notifications to a Telegram chat.
type AlertManager struct {
	token  string
	chatID string
	buffer chan string
	client *http.Client
	wg     sync.WaitGroup
	cancel context.CancelFunc
}

// New creates a new AlertManager instance and starts the background worker.
// It requires a Telegram bot token and the target chat ID.
func New(token, chatID string) *AlertManager {
	ctx, cancel := context.WithCancel(context.Background())

	am := &AlertManager{
		token:  token,
		chatID: chatID,
		buffer: make(chan string, defaultBufferSize),
		client: &http.Client{Timeout: defaultTimeout},
		cancel: cancel,
	}

	am.wg.Add(1)
	go am.runWorker(ctx)

	return am
}

// Notify pushes a message into the queue for asynchronous delivery.
// If the buffer is full, it drops the message to remain non-blocking for the main application.
func (am *AlertManager) Notify(msg string) {
	select {
	case am.buffer <- msg:
		// Message successfully queued
	default:
		// Buffer overflow: drop message to prevent system lag, log to stderr as fallback
		fmt.Printf("[AlertManager] Queue full, message dropped: %s\n", msg)
	}
}

// Stop gracefully shuts down the AlertManager, ensuring all queued messages are processed.
func (am *AlertManager) Stop() {
	close(am.buffer) // Signal the worker to stop after processing remaining messages
	am.cancel()      // Cancel any ongoing contexts
	am.wg.Wait()     // Wait for the worker to finish
}

// runWorker listens for incoming messages from the buffer and dispatches them.
func (am *AlertManager) runWorker(ctx context.Context) {
	defer am.wg.Done()
	defer func() {
		if r := recover(); r != nil {
			// Log the panic and potentially restart the worker
			fmt.Printf("[AlertManager] Worker panicked and recovered: %v\n", r)
		}
	}()

	url := fmt.Sprintf(telegramApiUrl, am.token)
	for msg := range am.buffer {
		if err := am.sendMessage(url, msg); err != nil {
			// TODO: log this to a file
			fmt.Printf("[AlertManager] Delivery failed: %v\n", err)
		}
	}
}

// sendMessage executes the HTTP POST request to the Telegram API.
func (am *AlertManager) sendMessage(url, text string) error {
	payload := TelegramPayload{
		ChatID: am.chatID,
		Text:   text,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := am.client.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram returned non-OK status: %d", resp.StatusCode)
	}

	return nil
}
