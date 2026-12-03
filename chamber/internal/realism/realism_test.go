package realism

import "testing"

func TestParse(t *testing.T) {
	for _, l := range []Level{Low, Medium, High} {
		got, err := Parse(l.String())
		if err != nil || got != l {
			t.Fatalf("round trip failed for %v", l)
		}
	}
	if _, err := Parse("extreme"); err == nil {
		t.Fatal("expected error for unknown level")
	}
}
