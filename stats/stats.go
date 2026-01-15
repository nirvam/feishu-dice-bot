package stats

import (
	"bytes"
	"embed"
	"fmt"
	"sort"
	"sync"
	"text/template"
	"time"

	"feishu-dice-bot-go/dice"
)

//go:embed report.tmpl
var reportTemplateFS embed.FS

var reportTemplate *template.Template

func init() {
	var err error
	reportTemplate, err = template.ParseFS(reportTemplateFS, "report.tmpl")
	if err != nil {
		panic(fmt.Sprintf("failed to parse report template: %v", err))
	}
}

// UserStats tracks the cumulative statistics for a single user
type UserStats struct {
	UserID       string
	DiceCount    int
	NaturalSum   int
	CriticalHigh int
	CriticalLow  int
}

// StatsManager handles the global state of user statistics
type StatsManager struct {
	mu        sync.RWMutex
	startTime time.Time
	users     map[string]*UserStats
}

// NewStatsManager initializes a new statistics manager
func NewStatsManager() *StatsManager {
	return &StatsManager{
		startTime: time.Now(),
		users:     make(map[string]*UserStats),
	}
}

// RecordRoll updates the statistics for a specific user based on a roll result
func (sm *StatsManager) RecordRoll(userID string, rollStats dice.Statistics) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if _, ok := sm.users[userID]; !ok {
		sm.users[userID] = &UserStats{UserID: userID}
	}
	u := sm.users[userID]
	u.DiceCount += rollStats.DiceCount
	u.NaturalSum += rollStats.NaturalSum
	u.CriticalHigh += rollStats.CriticalHigh
	u.CriticalLow += rollStats.CriticalLow
}

// ReportItem is a helper struct for template rendering and card generation
type ReportItem struct {
	DisplayID    string
	UserID       string // Added for card mentions
	DiceCount    int
	NaturalSum   int
	CriticalHigh int
	CriticalLow  int
}

// ReportData holds the aggregated data for reporting
type ReportData struct {
	StartTime string
	Items     []ReportItem
}

// GetReportData collects and sorts the statistics for reporting
func (sm *StatsManager) GetReportData() ReportData {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	// Convert map to slice for sorting and display
	var statsList []*UserStats
	for _, s := range sm.users {
		statsList = append(statsList, s)
	}

	// Sort by Natural Sum (descending) as a default ranking
	sort.Slice(statsList, func(i, j int) bool {
		return statsList[i].NaturalSum > statsList[j].NaturalSum
	})

	// Prepare data
	items := make([]ReportItem, len(statsList))
	for i, s := range statsList {
		displayID := s.UserID
		if len(displayID) > 8 {
			displayID = displayID[:8] + ".."
		}
		items[i] = ReportItem{
			DisplayID:    displayID,
			UserID:       s.UserID,
			DiceCount:    s.DiceCount,
			NaturalSum:   s.NaturalSum,
			CriticalHigh: s.CriticalHigh,
			CriticalLow:  s.CriticalLow,
		}
	}

	return ReportData{
		StartTime: sm.startTime.Format("2006-01-02 15:04:05"),
		Items:     items,
	}
}

// GetReport generates a formatted string report of all user statistics
func (sm *StatsManager) GetReport() string {
	data := sm.GetReportData()

	var buf bytes.Buffer
	if err := reportTemplate.Execute(&buf, data); err != nil {
		return fmt.Sprintf("Error generating report: %v", err)
	}

	return buf.String()
}
