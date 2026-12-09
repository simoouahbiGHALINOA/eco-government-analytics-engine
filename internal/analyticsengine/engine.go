package analyticsengine

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

var ErrInvalidCase = errors.New("invalid government case record")

const (
	StatusOpen       = "open"
	StatusInProgress = "in_progress"
	StatusCompleted  = "completed"
)

type Case struct {
	ID          string
	Status      string
	ReceivedAt  time.Time
	DueAt       time.Time
	CompletedAt *time.Time
}

type MonthlyTrend struct {
	Month     string
	Received  int
	Completed int
}

type Report struct {
	TotalCases            int
	OpenCases             int
	InProgressCases       int
	CompletedCases        int
	CompletionRatePercent float64
	SLAEligibleCases      int
	SLAOnTimeCases        int
	SLABreachedCases      int
	SLACompliancePercent  float64
	AverageResolutionDays float64
	MonthlyTrends         []MonthlyTrend
}

// Analyze derives caseload, SLA, completion, and monthly intake/completion metrics.
// A pending case enters the SLA denominator only once its due date has passed.
func Analyze(cases []Case, asOf time.Time) (Report, error) {
	if asOf.IsZero() {
		return Report{}, fmt.Errorf("as-of time: %w", ErrInvalidCase)
	}
	asOf = asOf.UTC()
	report := Report{TotalCases: len(cases)}
	seen := make(map[string]struct{}, len(cases))
	trends := make(map[string]*MonthlyTrend)
	var resolutionDays float64

	for _, record := range cases {
		if record.ID == "" || record.ReceivedAt.IsZero() || record.DueAt.IsZero() || record.DueAt.Before(record.ReceivedAt) {
			return Report{}, fmt.Errorf("case %q has invalid identity or dates: %w", record.ID, ErrInvalidCase)
		}
		if _, exists := seen[record.ID]; exists {
			return Report{}, fmt.Errorf("duplicate case %q: %w", record.ID, ErrInvalidCase)
		}
		seen[record.ID] = struct{}{}

		completed := record.Status == StatusCompleted
		if !oneOf(record.Status, StatusOpen, StatusInProgress, StatusCompleted) || (completed != (record.CompletedAt != nil)) {
			return Report{}, fmt.Errorf("case %q has inconsistent status: %w", record.ID, ErrInvalidCase)
		}
		if completed && record.CompletedAt.Before(record.ReceivedAt) {
			return Report{}, fmt.Errorf("case %q completed before intake: %w", record.ID, ErrInvalidCase)
		}

		receivedMonth := record.ReceivedAt.UTC().Format("2006-01")
		trend := trends[receivedMonth]
		if trend == nil {
			trend = &MonthlyTrend{Month: receivedMonth}
			trends[receivedMonth] = trend
		}
		trend.Received++

		switch record.Status {
		case StatusOpen:
			report.OpenCases++
		case StatusInProgress:
			report.InProgressCases++
		case StatusCompleted:
			report.CompletedCases++
			completionMonth := record.CompletedAt.UTC().Format("2006-01")
			completionTrend := trends[completionMonth]
			if completionTrend == nil {
				completionTrend = &MonthlyTrend{Month: completionMonth}
				trends[completionMonth] = completionTrend
			}
			completionTrend.Completed++
			resolutionDays += record.CompletedAt.Sub(record.ReceivedAt).Hours() / 24
			if !record.CompletedAt.After(record.DueAt) {
				report.SLAEligibleCases++
				report.SLAOnTimeCases++
			} else {
				report.SLAEligibleCases++
				report.SLABreachedCases++
			}
		default:
			return Report{}, fmt.Errorf("case %q has unknown status: %w", record.ID, ErrInvalidCase)
		}

		if !completed && asOf.After(record.DueAt) {
			report.SLAEligibleCases++
			report.SLABreachedCases++
		}
	}

	if report.TotalCases > 0 {
		report.CompletionRatePercent = float64(report.CompletedCases) * 100 / float64(report.TotalCases)
	}
	if report.SLAEligibleCases > 0 {
		report.SLACompliancePercent = float64(report.SLAOnTimeCases) * 100 / float64(report.SLAEligibleCases)
	}
	if report.CompletedCases > 0 {
		report.AverageResolutionDays = resolutionDays / float64(report.CompletedCases)
	}
	for _, trend := range trends {
		report.MonthlyTrends = append(report.MonthlyTrends, *trend)
	}
	sort.Slice(report.MonthlyTrends, func(i, j int) bool { return report.MonthlyTrends[i].Month < report.MonthlyTrends[j].Month })
	return report, nil
}

func oneOf(value string, choices ...string) bool {
	for _, choice := range choices {
		if value == choice {
			return true
		}
	}
	return false
}
