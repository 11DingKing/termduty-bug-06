package orchestration_test

import (
	"context"
	"testing"

	"termduty/internal/store"
)

func TestStatsReportsAllDeadLetteredFailures(t *testing.T) {
	svc, _, st := newSvc(t)
	for i := 0; i < 3; i++ {
		if err := st.Failures().Record(context.Background(), store.PermanentFailure{
			ID: "stats-failure-" + string(rune('a'+i)), TaskType: "ingest", TargetID: "target", Status: "dead",
		}); err != nil { t.Fatalf("record %d: %v", i, err) }
	}
	stats, err := svc.Query.Stats(context.Background())
	if err != nil { t.Fatalf("stats: %v", err) }
	if stats.DeadLettered != 3 { t.Fatalf("dead_lettered=%d want 3", stats.DeadLettered) }
}
