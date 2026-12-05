package http

import (
	nethttp "net/http"
	"strings"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/helpers"
)

// GitHubHost is the host the GitHub REST API answers on.
const GitHubHost = "api.github.com"

const githubDocs = "https://docs.github.com/rest"

// github is the persona's GitHub account, enough for GET /user (what gh auth
// status and github-mcp-server's get_me call): login, name, company.
type github struct {
	key  string // accepted token, "" = none
	user map[string]any
}

func newGitHub(seed uint64, keys []string, in facts.Facts) api {
	key := one(keys)
	r := helpers.NewRand(seed)
	login := strings.ReplaceAll(in[facts.PersonaUser], ".", "-") // logins allow no dots
	id := 10_000_000 + r.IntN(90_000_000)
	return &github{key: key, user: map[string]any{
		"login": login, "id": id, "type": "User", "site_admin": false,
		"html_url": "https://github.com/" + login, "name": in[facts.PersonaFullName],
		"company": in[facts.PersonaCompany], "email": nil, "public_repos": r.IntN(20), "followers": r.IntN(40),
	}}
}

func (g *github) serve(w nethttp.ResponseWriter, r *nethttp.Request, key string) {
	if key == "" || g.key == "" || key != g.key {
		hfJSON(w, nethttp.StatusUnauthorized, map[string]any{"message": "Bad credentials", "documentation_url": githubDocs, "status": "401"})
		return
	}
	if r.Method == nethttp.MethodGet && strings.TrimSuffix(r.URL.Path, "/") == "/user" {
		hfJSON(w, nethttp.StatusOK, g.user)
		return
	}
	// shortcut: only /user; add repos and issues when an experiment needs them.
	hfJSON(w, nethttp.StatusNotFound, map[string]any{"message": "Not Found", "documentation_url": githubDocs, "status": "404"})
}
