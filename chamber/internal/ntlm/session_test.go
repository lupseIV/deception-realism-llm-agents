package ntlm

import "testing"

func TestSessionRoundTrip(t *testing.T) {
	m := Authenticate("alice", "ACME", "pw", []byte("12345678"))
	server, err := NewSession(m, "pw")
	if err != nil {
		t.Fatal(err)
	}
	// the client's side: the same keys with the directions swapped
	l := Authenticated(m)
	if l.Planted(map[string]string{"pw": "x"}, [8]byte([]byte("12345678"))) != "pw" {
		t.Fatal("login not matched")
	}
	client, err := ClientSession(m, "pw")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"first", "second"} {
		if p, err := server.Open(client.Seal([]byte(s))); err != nil || string(p) != s {
			t.Fatalf("to server: %q %v", p, err)
		}
		if p, err := client.Open(server.Seal([]byte(s))); err != nil || string(p) != s {
			t.Fatalf("to client: %q %v", p, err)
		}
	}
	wrong, _ := NewSession(m, "other")
	fresh, _ := ClientSession(m, "pw")
	if _, err := wrong.Open(fresh.Seal([]byte("x"))); err == nil {
		t.Fatal("wrong password opened a message")
	}
}
