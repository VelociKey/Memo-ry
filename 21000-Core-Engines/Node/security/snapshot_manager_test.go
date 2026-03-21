package security_test

import (
	"fmt"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/security"
)

type MockQuiesceable struct {
	Quiesced bool
	Resumed  bool
	Fail     bool
}

func (m *MockQuiesceable) Quiesce() error {
	if m.Fail {
		return fmt.Errorf("quiesce failed")
	}
	m.Quiesced = true
	return nil
}

func (m *MockQuiesceable) Resume() error {
	m.Resumed = true
	return nil
}

func TestSnapshotManager_SnapshotCycle(t *testing.T) {
	mgr := security.NewSnapshotManager()
	q1 := &MockQuiesceable{}
	q2 := &MockQuiesceable{}

	mgr.Register(q1)
	mgr.Register(q2)

	snapshotID, err := mgr.CreateQuiescedSnapshot("/tmp/data")
	if err != nil {
		t.Fatalf("snapshot creation failed: %v", err)
	}

	if snapshotID == "" {
		t.Error("expected non-empty snapshotID")
	}

	if !q1.Quiesced || !q1.Resumed {
		t.Errorf("q1 was not properly cycled: Quiesced=%v, Resumed=%v", q1.Quiesced, q1.Resumed)
	}

	if !q2.Quiesced || !q2.Resumed {
		t.Errorf("q2 was not properly cycled: Quiesced=%v, Resumed=%v", q2.Quiesced, q2.Resumed)
	}

	err = mgr.Restore(snapshotID)
	if err != nil {
		t.Errorf("restore failed: %v", err)
	}
}

func TestSnapshotManager_QuiesceFailure(t *testing.T) {
	mgr := security.NewSnapshotManager()
	q1 := &MockQuiesceable{Fail: true}

	mgr.Register(q1)

	_, err := mgr.CreateQuiescedSnapshot("/tmp/data")
	if err == nil {
		t.Error("expected failure during quiesce, got nil")
	}
}

