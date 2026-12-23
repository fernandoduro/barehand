package native

import "testing"

func TestLevel1(t *testing.T) {
	if Answer() != 42 {
		t.Errorf("got %d, want 42", Answer())
	}
}
