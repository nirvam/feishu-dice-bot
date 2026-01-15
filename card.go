package main

import (
	"encoding/json"
	"fmt"
	"strconv"

	"feishu-dice-bot-go/stats"
)

// constructCard generates a Feishu interactive card for dice results
func constructCard(expression string, details string, total int) (string, error) {
	card := map[string]interface{}{
		"schema": "2.0",
		"config": map[string]bool{
			"wide_screen_mode": true,
		},
		"header": map[string]interface{}{
			"template": "blue",
			"title": map[string]string{
				"content": "🎲 掷骰结果",
				"tag":     "plain_text",
			},
		},
		"body": map[string]interface{}{
			"elements": []map[string]interface{}{
				{
					"tag":       "column_set",
					"flex_mode": "none",
					"background_style": "grey", // Optional: adds a subtle background to the whole set
					"columns": []map[string]interface{}{
						{
							"tag":    "column",
							"width":  "weighted",
							"weight": 3,
							"vertical_align": "top",
							"elements": []map[string]interface{}{
								{
									"tag": "div",
									"text": map[string]string{
										"tag":     "lark_md",
										"content": "**Expression:**\n" + expression,
									},
								},
								{
									"tag": "div",
									"text": map[string]string{
										"tag":     "lark_md",
										"content": "**Details:**\n<font color='grey'>" + details + "</font>",
									},
								},
							},
						},
						{
							"tag":    "column",
							"width":  "weighted",
							"weight": 1,
							"vertical_align": "center", // Center the total vertically
							"horizontal_align": "center",
							"elements": []map[string]interface{}{
								{
									"tag": "div",
									"text": map[string]string{
										"tag":     "lark_md",
										"content": fmt.Sprintf("**Total**\n<font color='green'>**%d**</font>", total),
									},
								},
							},
						},
					},
				},
			},
		},
	}

	bytes, err := json.Marshal(card)
	return string(bytes), err
}

// NewStatsCard generates a Feishu interactive card for the leaderboard using column_set for layout
func NewStatsCard(data stats.ReportData) (string, error) {
	elements := []map[string]interface{}{
		{
			"tag": "div",
			"text": map[string]string{
				"tag":     "lark_md",
				"content": "🕒 **Start Time:** " + data.StartTime,
			},
		},
		{
			"tag": "hr",
		},
	}

	// Helper to create a column
	createCol := func(content string, weight int) map[string]interface{} {
		return map[string]interface{}{
			"tag":    "column",
			"width":  "weighted",
			"weight": weight,
			"elements": []map[string]interface{}{
				{
					"tag": "div",
					"text": map[string]string{
						"tag":     "lark_md",
						"content": content,
					},
				},
			},
		}
	}

	// 1. Table Header
	headerRow := map[string]interface{}{
		"tag": "column_set",
		"flex_mode": "none",
		"background_style": "grey",
		"columns": []map[string]interface{}{
			createCol("**Rank**", 1),
			createCol("**User**", 3),
			createCol("**Dice**", 1),
			createCol("**Sum**", 1),
			createCol("**Crit**", 2),
		},
	}
	elements = append(elements, headerRow)

	// 2. Data Rows
	for i, item := range data.Items {
		// Use @Mention if UserID is available, otherwise DisplayID
		userStr := item.DisplayID
		if item.UserID != "" {
			userStr = fmt.Sprintf("<at id=\"%s\"></at>", item.UserID)
		}

		// Rank (1, 2, 3...)
		rank := i + 1
		rankIcon := strconv.Itoa(rank)
		if rank == 1 {
			rankIcon = "🥇"
		} else if rank == 2 {
			rankIcon = "🥈"
		} else if rank == 3 {
			rankIcon = "🥉"
		}

		critStr := fmt.Sprintf("H:%d L:%d", item.CriticalHigh, item.CriticalLow)

		row := map[string]interface{}{
			"tag": "column_set",
			"flex_mode": "none",
			"columns": []map[string]interface{}{
				createCol(rankIcon, 1),
				createCol(userStr, 3),
				createCol(strconv.Itoa(item.DiceCount), 1),
				createCol(strconv.Itoa(item.NaturalSum), 1),
				createCol(critStr, 2),
			},
		}
		elements = append(elements, row)
	}

	card := map[string]interface{}{
		"schema": "2.0", // Explicitly use schema 2.0 for advanced layout support if needed
		"config": map[string]interface{}{
			"wide_screen_mode": true,
		},
		"header": map[string]interface{}{
			"template": "turquoise",
			"title": map[string]string{
				"content": "📊 Dice Leaderboard",
				"tag":     "plain_text",
			},
		},
		"body": map[string]interface{}{
			"elements": elements,
		},
	}

	bytes, err := json.Marshal(card)
	return string(bytes), err
}
