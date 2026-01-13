package main

import (
	"time"

	alerter "github.com/tanmaij/async-telegram-alerter"
)

func main() {
	// 1. Initialize the manager with your credentials
	// In production, these should come from environment variables
	manager := alerter.New("YOUR_BOT_TOKEN", "YOUR_CHAT_ID")

	// 2. Send a test notification
	manager.Notify("Project TO: Order #12345 processed successfully!")

	// 3. Graceful shutdown demonstration
	// This ensures the message is sent before the program exits
	time.Sleep(2 * time.Second)
	manager.Stop()
}
