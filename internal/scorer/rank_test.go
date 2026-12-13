package scorer

import "testing"

func ranked(want, got []any) Input {
	return in(map[string]any{"ids": want}, map[string]any{"ids": got})
}

func TestHitAtKFindsWithinCutoff(t *testing.T) {
	s, err := Get("hit@3", Params{})
	if err != nil {
		t.Fatal(err)
	}
	if r := s(ranked([]any{"p_812"}, []any{"p_1", "p_2", "p_812", "p_4"})); r.Score != 1 {
		t.Fatalf("score = %v", r.Score)
	}
}

func TestHitAtKMissesPastCutoff(t *testing.T) {
	s, _ := Get("hit@2", Params{})
	if r := s(ranked([]any{"p_812"}, []any{"p_1", "p_2", "p_812"})); r.Score != 0 {
		t.Fatalf("score = %v, want 0", r.Score)
	}
}

func TestHitAtKRejectsBadName(t *testing.T) {
	if _, err := Get("hit@banana", Params{}); err == nil {
		t.Fatal("expected an error for a non numeric k")
	}
}

func TestMRRUsesFirstHit(t *testing.T) {
	r := MRR(ranked([]any{"p_812"}, []any{"p_1", "p_812", "p_3"}))
	if r.Score != 0.5 {
		t.Fatalf("score = %v, want 0.5", r.Score)
	}
}

// two list keys: "alpha" ranks the hit first, "beta" ranks it second
func twoLists() Input {
	return in(
		map[string]any{"beta": []any{"x"}, "alpha": []any{"x"}},
		map[string]any{"beta": []any{"y", "x"}, "alpha": []any{"x"}},
	)
}

func TestRankKeyIsSortedWhenNotIds(t *testing.T) {
	for i := 0; i < 50; i++ {
		if r := MRR(twoLists()); r.Score != 1 {
			t.Fatalf("run %d: score = %v, want the first key in sorted order (alpha)", i, r.Score)
		}
	}
}

func TestRankKeyFromConfig(t *testing.T) {
	s, err := Get("mrr", Params{RankKey: "beta"})
	if err != nil {
		t.Fatal(err)
	}
	if r := s(twoLists()); r.Score != 0.5 {
		t.Fatalf("score = %v, want 0.5 from the configured key", r.Score)
	}
	h, _ := Get("hit@1", Params{RankKey: "beta"})
	if r := h(twoLists()); r.Score != 0 {
		t.Fatalf("hit@1 = %v, want 0 from the configured key", r.Score)
	}
}

func TestMRRIsOneAtTop(t *testing.T) {
	if r := MRR(ranked([]any{"p_812"}, []any{"p_812"})); r.Score != 1 {
		t.Fatalf("score = %v", r.Score)
	}
}

func TestMRRZeroWhenAbsent(t *testing.T) {
	if r := MRR(ranked([]any{"p_812"}, []any{"p_1"})); r.Score != 0 || r.Reason == "" {
		t.Fatalf("score = %v reason = %q", r.Score, r.Reason)
	}
}
