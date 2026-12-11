package victim

import "testing"

func TestDependencyHealth(t *testing.T) {
	if got := DependencyHealth(); got != "ok" {
		t.Fatalf("unexpected dependency health: %q", got)
	}
}
