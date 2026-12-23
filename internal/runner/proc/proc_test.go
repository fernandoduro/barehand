package proc

import (
	"context"
	"strings"
	"testing"
)

func TestCaptureIsBounded(t *testing.T) {
	res := Run(context.Background(), Command{Dir: t.TempDir(), Limit: 100, Path: "sh",
		Args: []string{"-c", `head -c 1000000 /dev/zero | tr '\0' x`}})
	if res.Err != nil || len(res.Output) != 100 {
		t.Fatalf("captured %d bytes, error %v", len(res.Output), res.Err)
	}
	if want := strings.Repeat("x", 100) + TruncationMarker; res.Shown() != want {
		t.Errorf("shown %q", res.Shown())
	}
}
