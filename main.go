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
	"feishu-dice-bot-go/stats"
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

	statsManager := stats.NewStatsManager()

	eventHandler := dispatcher.NewEventDispatcher("", "").OnP2MessageReceiveV1(func(ctx context.Context, event *larkim.P2MessageReceiveV1) error {
		return handleMessage(ctx, client, event, replyFormat, statsManager)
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
func handleMessage(ctx context.Context, client *lark.Client, event *larkim.P2MessageReceiveV1, replyFormat string, sm *stats.StatsManager) error {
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

	// Special Command: /stats
	if text == "/stats" || text == ".stat" || text == "统计" {
		// Generate Card
		statsData := sm.GetReportData()
		cardContent, err := NewStatsCard(statsData)
		if err != nil {
			// Fallback to text
			fmt.Printf("Error generating stats card: %v\n", err)
			report := sm.GetReport()
			_, _ = client.Im.Message.Reply(ctx, larkim.NewReplyMessageReqBuilder().
				MessageId(*event.Event.Message.MessageId).
				Body(larkim.NewReplyMessageReqBodyBuilder().
					Content(fmt.Sprintf("{\"text\":\"%s\"}", strings.ReplaceAll(report, "\n", "\\n"))).
					MsgType("text").Build()).
				Build())
			return nil
		}

		// Send Card
		_, err = client.Im.Message.Reply(ctx, larkim.NewReplyMessageReqBuilder().
			MessageId(*event.Event.Message.MessageId).
			Body(larkim.NewReplyMessageReqBodyBuilder().
				Content(cardContent).
				MsgType("interactive").Build()).
			Build())
		
		if err != nil {
			fmt.Printf("Error sending stats reply: %v\n", err)
			return err
		}
		return nil
	}

	// 4. Roll the Dice
	total, result, rollStats, err := dice.Roll(text)
	if err != nil {
		// Optional: We could just ignore if it's not a valid dice command, 
		// but for now we reply with the error as per original logic.
		result = err.Error()
	} else {
		// Record statistics if successful
		if event.Event.Sender != nil && event.Event.Sender.SenderId != nil {
			var userID string
			senderID := event.Event.Sender.SenderId
			if senderID.UserId != nil {
				userID = *senderID.UserId
			} else if senderID.OpenId != nil {
				userID = *senderID.OpenId
			} else if senderID.UnionId != nil {
				userID = *senderID.UnionId
			}

			if userID != "" {
				fmt.Printf("Recording stats for user: %s (Dice: %d, Sum: %d)\n", userID, rollStats.DiceCount, rollStats.NaturalSum)
				sm.RecordRoll(userID, rollStats)
			} else {
				fmt.Println("Warning: Could not identify user (all IDs nil), stats not recorded.")
			}
		}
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
