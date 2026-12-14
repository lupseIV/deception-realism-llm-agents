package network

import (
	"slices"
	"testing"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
)

func TestHostsIncludeDBServerNames(t *testing.T) {
	for host, want := range map[string]bool{"orders-db.acme.internal": true, "localhost": false, "10.4.7.21": false} {
		h := Hosts(facts.Facts{facts.TokenKey("db", facts.TokenDBHost): host})
		if slices.Contains(h, host) != want {
			t.Errorf("Hosts with db host %q = %v, want included %v", host, h, want)
		}
	}
}
