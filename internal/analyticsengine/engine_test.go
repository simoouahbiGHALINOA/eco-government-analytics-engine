package analyticsengine

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestAnalyzeComputesCaseloadSLACompletionAndMonthlyTrends(t *testing.T) {
	jan1 := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	jan3 := jan1.Add(48 * time.Hour)
	jan5 := jan1.Add(96 * time.Hour)
	feb1 := time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)
	feb5 := feb1.Add(96 * time.Hour)
	cases := []Case{
		{ID: "done-on-time", Status: StatusCompleted, ReceivedAt: jan1, DueAt: jan5, CompletedAt: &jan3},
		{ID: "done-late", Status: StatusCompleted, ReceivedAt: jan1, DueAt: jan3, CompletedAt: &feb1},
		{ID: "overdue", Status: StatusInProgress, ReceivedAt: feb1, DueAt: feb5},
		{ID: "not-due", Status: StatusOpen, ReceivedAt: feb1, DueAt: time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)},
	}
	got, err := Analyze(cases, feb5.Add(24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if got.TotalCases != 4 || got.OpenCases != 1 || got.InProgressCases != 1 || got.CompletedCases != 2 {
		t.Fatalf("unexpected caseload metrics: %#v", got)
	}
	if got.CompletionRatePercent != 50 || got.SLAEligibleCases != 3 || got.SLAOnTimeCases != 1 || got.SLABreachedCases != 2 || got.SLACompliancePercent != 100.0/3 {
		t.Fatalf("unexpected completion/SLA metrics: %#v", got)
	}
	if got.AverageResolutionDays != 16.5 {
		t.Fatalf("AverageResolutionDays = %v, want 16.5", got.AverageResolutionDays)
	}
	wantTrends := []MonthlyTrend{{Month: "2026-01", Received: 2, Completed: 1}, {Month: "2026-02", Received: 2, Completed: 1}}
	if !reflect.DeepEqual(got.MonthlyTrends, wantTrends) {
		t.Fatalf("MonthlyTrends = %#v, want %#v", got.MonthlyTrends, wantTrends)
	}
}

func TestAnalyzeRejectsInconsistentAndDuplicateCases(t *testing.T) {
	now := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	completed := now.Add(time.Hour)
	_, err := Analyze([]Case{{ID: "x", Status: StatusOpen, ReceivedAt: now, DueAt: now, CompletedAt: &completed}}, now)
	if !errors.Is(err, ErrInvalidCase) {
		t.Fatalf("inconsistent status error = %v, want ErrInvalidCase", err)
	}
	record := Case{ID: "x", Status: StatusOpen, ReceivedAt: now, DueAt: now}
	_, err = Analyze([]Case{record, record}, now)
	if !errors.Is(err, ErrInvalidCase) {
		t.Fatalf("duplicate error = %v, want ErrInvalidCase", err)
	}
}

func TestAnalyzeEmptyInputHasZeroRates(t *testing.T) {
	report, err := Analyze(nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if report.CompletionRatePercent != 0 || report.SLACompliancePercent != 0 || len(report.MonthlyTrends) != 0 {
		t.Fatalf("unexpected empty report: %#v", report)
	}
}
