package handlers

import "testing"

func TestCloneStageNames_DoesNotShareBackingArray(t *testing.T) {
	in := []string{"screen", "onsite"}
	out := CloneStageNames(in)
	out[0] = "changed"
	if in[0] != "screen" {
		t.Fatalf("input mutated to %v", in)
	}
}

func TestCountAtFunnelStage_SkipsRejected(t *testing.T) {
	if CountAtFunnelStage("screen", "rejected", "screen") {
		t.Fatal("rejected candidate should not count in funnel stage")
	}
}

func TestAverageCycleDays_SimpleMean(t *testing.T) {
	got := AverageCycleDays([]float64{2, 4})
	if got != 3 {
		t.Fatalf("average=%v, want 3", got)
	}
}

func TestParseAdvanceAction_UnknownErrors(t *testing.T) {
	_, err := ParseAdvanceAction("skip")
	if err == nil {
		t.Fatal("unknown action should return error")
	}
}

func TestSourceHiredRate_Percent(t *testing.T) {
	got := SourceHiredRate(1, 4)
	if got != 25 {
		t.Fatalf("hired rate=%v, want 25", got)
	}
}
