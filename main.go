package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"
	"github.com/larksuite/oapi-sdk-go/v3/event/dispatcher"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	larkws "github.com/larksuite/oapi-sdk-go/v3/ws"

	"feishu-dice-bot-go/dice"
)

func main() {
	// Load .env file if it exists, otherwise ignore (assume env vars are set)
	_ = godotenv.Load()

	appID := os.Getenv("APP_ID")
	appSecret := os.Getenv("APP_SECRET")

	if appID == "" || appSecret == "" {
		fmt.Println("Warning: APP_ID or APP_SECRET is empty. Please set them in .env or environment variables.")
	}

	client := lark.NewClient(appID, appSecret)

	replyFormat := os.Getenv("REPLY_FORMAT")
	if replyFormat == "" {
		replyFormat = "text"
	}
	fmt.Printf("Reply format: %s\n", replyFormat)

	eventHandler := dispatcher.NewEventDispatcher("", "").OnP2MessageReceiveV1(func(ctx context.Context, event *larkim.P2MessageReceiveV1) error {
		return handleMessage(ctx, client, event, replyFormat)
	})

	wsClient := larkws.NewClient(appID, appSecret,
		larkws.WithEventHandler(eventHandler),
		larkws.WithLogLevel(larkcore.LogLevelDebug),
	)

	err := wsClient.Start(context.Background())
	if err != nil {
		panic(err)
	}
}

// handleMessage processes the incoming message event
func handleMessage(ctx context.Context, client *lark.Client, event *larkim.P2MessageReceiveV1, replyFormat string) error {
	// 1. Defensive checks for nil pointers
	if event == nil || event.Event == nil || event.Event.Message == nil || event.Event.Message.Content == nil {
		fmt.Println("Received invalid event structure (nil fields)")
		return nil
	}

	// 2. Parse JSON content safely
	contentMap := make(map[string]string)
	if err := json.Unmarshal([]byte(*event.Event.Message.Content), &contentMap); err != nil {
		fmt.Printf("Error unmarshalling message content: %v\n", err)
		return nil // Acknowledge event to prevent retries on bad data
	}
	text := contentMap["text"]

	// 3. Handle Mentions (Remove @Bot)
	if event.Event.Message.ChatType != nil && *event.Event.Message.ChatType == "group" {
		for _, mention := range event.Event.Message.Mentions {
			if mention.Key != nil {
				text = strings.ReplaceAll(text, *mention.Key, "")
			}
		}
	}
	text = strings.TrimSpace(text)

	// 4. Roll the Dice
	total, result, err := dice.Roll(text)
	if err != nil {
		// Optional: We could just ignore if it's not a valid dice command, 
		// but for now we reply with the error as per original logic.
		result = err.Error()
	}

	if event.Event.Message.MessageId == nil {
		fmt.Println("MessageID is nil, cannot reply")
		return nil
	}

		// 5. Reply to the user
		var respBody string
		var msgType string
	
		if replyFormat == "card" {
			cardContent, err := constructCard(text, result, total)
			if err != nil {
				fmt.Printf("Error constructing card: %v\n", err)
				// Fallback to text on error
				msgType = "text"
				respBody = fmt.Sprintf("{\"text\":\"%s = %d\"}", result, total)
			} else {
				msgType = "interactive"
				respBody = cardContent
			}
		} else {
			msgType = "text"
			respBody = fmt.Sprintf("{\"text\":\"%s = %d\"}", result, total)
		}
	_, err = client.Im.Message.Reply(ctx, larkim.NewReplyMessageReqBuilder().
	                MessageId(*event.Event.Message.MessageId).
	                Body(larkim.NewReplyMessageReqBodyBuilder().
	                        Content(respBody).
	                        MsgType(msgType).			Build()).
		Build())

	if err != nil {
		fmt.Printf("Error sending reply: %v\n", err)
		return err
	}

	return nil
}
