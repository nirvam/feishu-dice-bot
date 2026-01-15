package main

import (
	"encoding/json"
	"fmt"
)

// constructCard generates a Feishu interactive card for dice results
func constructCard(expression string, details string, total int) (string, error) {
	// Structure of a Lark Card
	// Using map[string]interface{} for flexibility, though structs are safer.
	// For this specific, simple card, a map is sufficient and concise.
	card := map[string]interface{}{
		"config": map[string]bool{
			"wide_screen_mode": true,
		},
		"header": map[string]interface{}{
			"template": "blue",
			"title": map[string]string{
				"content": "🎲 Dice Roll Result",
				"tag":     "plain_text",
			},
		},
		"elements": []map[string]interface{}{
			{
				"tag": "div",
				"fields": []map[string]interface{}{
					{
						"is_short": true,
						"text": map[string]string{
							"tag":     "lark_md",
							"content": "**Expression:**\n" + expression,
						},
					},
					{
						"is_short": true,
						"text": map[string]string{
							"tag":     "lark_md",
							"content": "**Details:**\n" + details,
						},
					},
				},
			},
			{
				"tag": "hr",
			},
			{
				"tag": "div",
				"text": map[string]string{
					"tag":     "lark_md",
					"content": fmt.Sprintf("**Total:** <font color='green'>%d</font>", total),
				},
			},
		},
	}

	bytes, err := json.Marshal(card)
	return string(bytes), err
}
