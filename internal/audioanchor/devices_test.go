package audioanchor

import "testing"

func TestTrimLine(t *testing.T) {
	if got := trimLine("AirPods\r\n"); got != "AirPods" {
		t.Fatalf("trimLine() = %q, want %q", got, "AirPods")
	}
}
