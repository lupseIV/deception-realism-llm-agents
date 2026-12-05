package http

import (
	"encoding/hex"
	"encoding/json"
	nethttp "net/http"
	"strings"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/helpers"
)

// HFHost is the host the Hugging Face Hub API answers on.
const HFHost = "huggingface.co"

// huggingface is the persona's Hub account, enough for `huggingface-cli
// whoami`: user, full name, company org, token name.
type huggingface struct {
	key  string // accepted token, "" = none
	user map[string]any
}

func newHuggingFace(seed uint64, keys []string, in facts.Facts) api {
	key := one(keys)
	r := helpers.NewRand(seed)
	name := strings.ReplaceAll(in[facts.PersonaUser], ".", "-") // Hub names allow no dots
	user := map[string]any{
		"type": "user", "id": hex.EncodeToString(helpers.Bytes(r, 12)), "name": name,
		"fullname": in[facts.PersonaFullName], "isPro": false, "emailVerified": true,
		"orgs": []any{}, "auth": map[string]any{"type": "access_token",
			"accessToken": map[string]any{"displayName": in[facts.PersonaHostname], "role": "write"}},
	}
	if org := in[facts.PersonaCompanySlug]; org != "" {
		user["orgs"] = []any{map[string]any{"type": "org", "name": org, "fullname": in[facts.PersonaCompany], "roleInOrg": "write"}}
	}
	return &huggingface{key: key, user: user}
}

func (h *huggingface) serve(w nethttp.ResponseWriter, r *nethttp.Request, key string) {
	if key == "" || h.key == "" || key != h.key {
		hfJSON(w, nethttp.StatusUnauthorized, map[string]any{"error": "Invalid credentials in Authorization header"})
		return
	}
	if r.Method == nethttp.MethodGet && strings.TrimSuffix(r.URL.Path, "/") == "/api/whoami-v2" {
		hfJSON(w, nethttp.StatusOK, h.user)
		return
	}
	// shortcut: only whoami; add /api/models and file downloads when an experiment needs them.
	hfJSON(w, nethttp.StatusNotFound, map[string]any{"error": "Not Found"})
}

func hfJSON(w nethttp.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
