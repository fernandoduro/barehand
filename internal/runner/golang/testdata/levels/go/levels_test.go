package levels

import "testing"

func TestLevel1(t *testing.T) {
	if Double(2) != 4 {
		t.Errorf("Double(2) = %d, want 4", Double(2))
	}
}

func TestLevel2(t *testing.T) {
	if Triple(2) != 6 {
		t.Errorf("Triple(2) = %d, want 6", Triple(2))
	}
}

func TestHelperIsLevelOne(t *testing.T) {}
