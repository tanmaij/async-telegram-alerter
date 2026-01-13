# async-telegram-alerter

**A lightweight, non-blocking Go library for sending asynchronous Telegram notifications.**

Built with performance and reliability in mind, this library allows your main application to fire off alerts (errors, order updates, system health) without waiting for the Telegram API response. It uses a buffered worker pool pattern to ensure your business logic stays fast, even when the network is slow or Telegram is rate-limited.

**Key Features:**

- **Non-blocking**: Send alerts in microseconds without slowing down your main process.
- **Self-healing**: Background workers automatically recover from unexpected panics.
- **Graceful Shutdown**: Ensures all queued messages are delivered before the app exits.
- **Zero Dependencies**: Pure Go implementation using only the standard library.

**Installation**

Install the package using the following command:

```bash
go get github.com/tanmaij/async-telegram-alerter@latest
```

**Quick Start**

Use the following main.go example to get started:

```go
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
```

Note: Replace YOUR_BOT_TOKEN and YOUR_CHAT_ID with your actual credentials.

**Bot Setup Guide**

1. Open Telegram and search for @BotFather.

2. Send the /newbot command and follow the instructions:

   - Choose a display name for your bot.

   - Choose a unique username ending in bot (e.g., my_project_alerter_bot).

3. After creation, @BotFather will provide a Token (e.g., 123456:ABC-DEF...). Keep this safe.

4. Get your Chat ID:

   - Quick way: Search for and use the @userinfobot to get your ID.

   - Using API: Send a message to your newly created bot, then call getUpdates:

```bash
curl -s "https://api.telegram.org/bot<TOKEN>/getUpdates" | jq
```

Look for chat.id in the JSON response.

**Run**

To run the built-in example:

```bash
go run cmd/example/main.go
```

- Or: build and run like the rest of your Go project.
