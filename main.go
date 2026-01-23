package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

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
	// Load .env file, ignore if missing (rely on env vars)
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
	// Initialize deduplication cache with 5-minute TTL
	dedupCache := NewDedupCache(5 * time.Minute)

	eventHandler := dispatcher.NewEventDispatcher("", "").OnP2MessageReceiveV1(func(ctx context.Context, event *larkim.P2MessageReceiveV1) error {
		return handleMessage(ctx, client, event, replyFormat, statsManager, dedupCache)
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
func handleMessage(ctx context.Context, client *lark.Client, event *larkim.P2MessageReceiveV1, replyFormat string, sm *stats.StatsManager, cache *DedupCache) error {
	if event == nil || event.Event == nil || event.Event.Message == nil || event.Event.Message.Content == nil {
		fmt.Println("Received invalid event structure (nil fields)")
		return nil
	}

	// Idempotency Check: Use RequestId (EventID) to prevent duplicate processing
	if uniqueID := event.RequestId(); uniqueID != "" {
		if cache.IsDuplicate(uniqueID) {
			fmt.Printf("Ignored duplicate event: %s\n", uniqueID)
			return nil
		}
	}

	contentMap := make(map[string]string)
	if err := json.Unmarshal([]byte(*event.Event.Message.Content), &contentMap); err != nil {
		fmt.Printf("Error unmarshalling message content: %v\n", err)
		return nil
	}
	text := contentMap["text"]

	// Handle Mentions (Remove @Bot)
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
		statsData := sm.GetReportData()
		cardContent, err := NewStatsCard(statsData)
		if err != nil {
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

	total, result, rollStats, err := dice.ParticipleRoll(text)
	if err != nil {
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

	var respBody string
	var msgType string

	if replyFormat == "card" {
		cardContent, err := constructCard(text, result, total)
		if err != nil {
			fmt.Printf("Error constructing card: %v\n", err)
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
			MsgType(msgType).Build()).
		Build())

	if err != nil {
		fmt.Printf("Error sending reply: %v\n", err)
		return err
	}

	return nil
}

// -------------------------------------------------------------------------
// DedupCache Implementation
// -------------------------------------------------------------------------

// DedupCache stores event IDs to prevent duplicate processing
type DedupCache struct {
	mu   sync.Mutex
	seen map[string]time.Time
	ttl  time.Duration
}

// NewDedupCache creates a new cache and starts a background cleanup routine
func NewDedupCache(ttl time.Duration) *DedupCache {
	c := &DedupCache{
		seen: make(map[string]time.Time),
		ttl:  ttl,
	}
	// Start background cleanup
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			c.cleanup()
		}
	}()
	return c
}

// IsDuplicate checks if the key has been seen recently.
// If it has NOT been seen, it marks it as seen and returns false.
// If it HAS been seen, it returns true.
func (c *DedupCache) IsDuplicate(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.seen[key]; exists {
		return true
	}

	c.seen[key] = time.Now()
	return false
}

func (c *DedupCache) cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for k, t := range c.seen {
		if now.Sub(t) > c.ttl {
			delete(c.seen, k)
		}
	}
}
