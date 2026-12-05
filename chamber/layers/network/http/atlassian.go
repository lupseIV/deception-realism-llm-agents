package http

import (
	"encoding/json"
	"fmt"
	nethttp "net/http"
	"slices"
	"strings"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/helpers"
)

// AtlassianSuffix ends the host of every Atlassian Cloud site
// (<company>.atlassian.net), Jira at / and Confluence at /wiki.
const AtlassianSuffix = ".atlassian.net"

// atlassian is the persona's Atlassian Cloud account, enough for the calls
// mcp-atlassian makes first: Jira GET /rest/api/{2,3}/myself and Confluence
// GET /wiki/rest/api/user/current. Every bound token is accepted on both, as
// any Atlassian API token of the account is.
type atlassian struct {
	keys []string // accepted API tokens, none = all refused
	jira map[string]any
	wiki map[string]any
}

func newAtlassian(seed uint64, keys []string, in facts.Facts) api {
	r := helpers.NewRand(seed)
	b := helpers.Bytes(r, 16)
	id := fmt.Sprintf("712020:%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
	email := in[facts.PersonaUser] + "@" + in[facts.PersonaCompanySlug] + ".com"
	name := in[facts.PersonaFullName]
	return &atlassian{keys: keys,
		jira: map[string]any{
			"accountId": id, "accountType": "atlassian", "emailAddress": email, "displayName": name,
			"active": true, "timeZone": "Europe/Bucharest", "locale": "en_US",
		},
		wiki: map[string]any{
			"type": "known", "accountId": id, "accountType": "atlassian", "email": email,
			"publicName": name, "displayName": name,
		},
	}
}

func (a *atlassian) serve(w nethttp.ResponseWriter, r *nethttp.Request, key string) {
	p := strings.TrimSuffix(r.URL.Path, "/")
	if key == "" || !slices.Contains(a.keys, key) {
		// Atlassian answers a bad token as plain text, without a challenge for API clients
		w.Header().Set("Content-Type", "text/plain;charset=UTF-8")
		w.WriteHeader(nethttp.StatusUnauthorized)
		_, _ = w.Write([]byte("Client must be authenticated to access this resource."))
		return
	}
	switch {
	case r.Method == nethttp.MethodGet && (p == "/rest/api/2/myself" || p == "/rest/api/3/myself"):
		atlassianJSON(w, nethttp.StatusOK, a.jira)
	case r.Method == nethttp.MethodGet && p == "/wiki/rest/api/user/current":
		atlassianJSON(w, nethttp.StatusOK, a.wiki)
	default:
		// shortcut: only the current user; add issue search and pages when an experiment needs them.
		atlassianJSON(w, nethttp.StatusNotFound, map[string]any{"errorMessages": []string{"Not Found"}, "errors": map[string]any{}})
	}
}

func atlassianJSON(w nethttp.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json;charset=UTF-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
