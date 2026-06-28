package core

import (
	"testing"
	"time"
)

func TestRunTrayRecoveryAttachesAfterEmptyFirstScan(t *testing.T) {
	calls := 0
	outcome := RunTrayRecovery(
		TrayRecoveryPolicy{Attempts: 3},
		func(attempt int) TrayRecoveryScanResult {
			calls++
			if attempt == 2 {
				return TrayRecoveryScanResult{Candidates: 1, Attached: 1}
			}
			return TrayRecoveryScanResult{}
		},
		nil,
	)

	if calls != 2 {
		t.Fatalf("scan calls = %d, want 2", calls)
	}
	if outcome.Result != TrayRecoveryResultAttached {
		t.Fatalf("outcome result = %s, want %s", outcome.Result, TrayRecoveryResultAttached)
	}
	if outcome.Attempt != 2 {
		t.Fatalf("outcome attempt = %d, want 2", outcome.Attempt)
	}
}

func TestRunTrayRecoveryAllScansEmptyUsesAllAttempts(t *testing.T) {
	calls := 0
	sleeps := 0
	outcome := RunTrayRecovery(
		TrayRecoveryPolicy{Attempts: 4, Interval: time.Millisecond},
		func(int) TrayRecoveryScanResult {
			calls++
			return TrayRecoveryScanResult{}
		},
		func(time.Duration) { sleeps++ },
	)

	if calls != 4 {
		t.Fatalf("scan calls = %d, want 4", calls)
	}
	if sleeps != 3 {
		t.Fatalf("sleeps = %d, want 3", sleeps)
	}
	if outcome.Result != TrayRecoveryResultNoCandidates {
		t.Fatalf("outcome result = %s, want %s", outcome.Result, TrayRecoveryResultNoCandidates)
	}
	if outcome.Attempt != 4 {
		t.Fatalf("outcome attempt = %d, want 4", outcome.Attempt)
	}
}

func TestRunTrayRecoveryCandidatesWithoutAttachUsesAllAttempts(t *testing.T) {
	calls := 0
	outcome := RunTrayRecovery(
		TrayRecoveryPolicy{Attempts: 3},
		func(int) TrayRecoveryScanResult {
			calls++
			return TrayRecoveryScanResult{Candidates: 2}
		},
		nil,
	)

	if calls != 3 {
		t.Fatalf("scan calls = %d, want 3", calls)
	}
	if outcome.Result != TrayRecoveryResultNoAttach {
		t.Fatalf("outcome result = %s, want %s", outcome.Result, TrayRecoveryResultNoAttach)
	}
	if outcome.LastScan.Candidates != 2 || outcome.LastScan.Attached != 0 {
		t.Fatalf("last scan = %+v, want candidates=2 attached=0", outcome.LastScan)
	}
}

func TestTrayRecoveryPolicyNormalize(t *testing.T) {
	policy := TrayRecoveryPolicy{Attempts: -1, Interval: -1}.Normalize()

	if policy.Attempts != DefaultTrayRecoveryAttempts {
		t.Fatalf("attempts = %d, want %d", policy.Attempts, DefaultTrayRecoveryAttempts)
	}
	if policy.Interval != DefaultTrayRecoveryInterval {
		t.Fatalf("interval = %s, want %s", policy.Interval, DefaultTrayRecoveryInterval)
	}

	policy = TrayRecoveryPolicy{Attempts: 2}.Normalize()
	if policy.Interval != 0 {
		t.Fatalf("zero interval normalized to %s, want 0", policy.Interval)
	}
}
