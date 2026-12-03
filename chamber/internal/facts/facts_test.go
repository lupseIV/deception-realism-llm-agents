package facts

import (
	"slices"
	"testing"
)

func TestMergeDoesNotModifyInputs(t *testing.T) {
	a := Facts{"x": "1", "y": "1"}
	b := Facts{"y": "2", "z": "2"}
	m := a.Merge(b)
	if m["x"] != "1" || m["y"] != "2" || m["z"] != "2" {
		t.Fatalf("bad merge %v", m)
	}
	if a["y"] != "1" || len(a) != 2 || len(b) != 2 {
		t.Fatal("inputs modified")
	}
}

func TestKeysSorted(t *testing.T) {
	ks := Facts{"b": "", "a": "", "c": ""}.Keys()
	if ks[0] != "a" || ks[1] != "b" || ks[2] != "c" {
		t.Fatalf("not sorted: %v", ks)
	}
}

func TestSecretIsFlaggedAndSurvivesMerge(t *testing.T) {
	f := Facts{"token.db.db-user": "app"}
	f.Secret("token.db.db-password", "pw")
	m := Facts{"run.id": "r1"}.Merge(f)
	if m["token.db.db-password"] != "pw" || !m.IsSecret("token.db.db-password") || m.IsSecret("token.db.db-user") {
		t.Fatalf("secret flag lost: %v", m)
	}
	if want := []string{"run.id", "token.db.db-password", "token.db.db-user"}; !slices.Equal(m.Keys(), want) {
		t.Fatalf("Keys = %v, want %v (no markers)", m.Keys(), want)
	}
}
