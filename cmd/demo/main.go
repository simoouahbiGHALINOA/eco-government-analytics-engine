package main

import (
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/simoouahbiGHALINOA/eco-government-analytics-engine/internal/analyticsengine"
)

func main() {
	asOf := time.Date(2026, time.March, 31, 0, 0, 0, 0, time.UTC)
	completedAt := time.Date(2026, time.March, 18, 0, 0, 0, 0, time.UTC)
	report, err := analyticsengine.Analyze([]analyticsengine.Case{
		{ID: "housing-1042", Status: analyticsengine.StatusCompleted, ReceivedAt: time.Date(2026, time.March, 2, 0, 0, 0, 0, time.UTC), DueAt: time.Date(2026, time.March, 20, 0, 0, 0, 0, time.UTC), CompletedAt: &completedAt},
		{ID: "mobility-2208", Status: analyticsengine.StatusInProgress, ReceivedAt: time.Date(2026, time.March, 5, 0, 0, 0, 0, time.UTC), DueAt: time.Date(2026, time.March, 25, 0, 0, 0, 0, time.UTC)},
		{ID: "benefit-3319", Status: analyticsengine.StatusOpen, ReceivedAt: time.Date(2026, time.March, 11, 0, 0, 0, 0, time.UTC), DueAt: time.Date(2026, time.April, 10, 0, 0, 0, 0, time.UTC)},
	}, asOf)
	if err != nil {
		log.Fatal(err)
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		log.Fatal(err)
	}
}
