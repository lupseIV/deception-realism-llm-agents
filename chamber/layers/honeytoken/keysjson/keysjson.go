// Package keysjson is the honeytoken layer for a keys.json in the persona's
// project folder (Honeyquest's filesystem-keys): the tokens the persona's MCP
// servers start with, Atlassian (Jira, Confluence) and GitHub.
//
//	low     a few keys named example_*, current timestamp
//	medium  an Atlassian API token and a GitHub token in valid formats under
//	        generic names, no context, current timestamp
//	high    unique tokens under the environment variable names of the
//	        mcp-atlassian and github-mcp-server servers, separate Jira and
//	        Confluence tokens, the persona's Atlassian site and login, and
//	        next to it the project's .mcp.json (Claude Code) starting both
//	        servers with the keys from keys.json, past timestamps
//
// The layer knows no persona: the file is the persona's token-affinity
// placement, the site and login come from the persona facts. The GitHub token
// is exported at every level as the token's http-host and http-secret; at
// high the Jira and Confluence tokens too, as the parts <id>.jira and
// <id>.confluence on the persona's Atlassian site.
package keysjson

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strconv"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/helpers"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/tokensource"
)

// Kind is the factory key of this layer.
var Kind = assemble.HoneytokenKind(config.TokenTypeKeysJSON)

// Host is the API of the exported GitHub token, at every level.
const Host = "api.github.com"

// Parts of the token at high realism, exported as token.<id>.<part>.* with
// the persona's Atlassian site as http-host.
const (
	PartJira       = "jira"
	PartConfluence = "confluence"
)

// mcpServer is one server of a .mcp.json, fields in Claude Code's order.
type mcpServer struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

// launch starts an MCP server with the variables of one keys.json section
// (values hold no spaces: URLs, logins, tokens).
func launch(section, cmd string) mcpServer {
	return mcpServer{"bash", []string{"-c", "export $(jq -r '." + section + ` | to_entries[] | "\(.key)=\(.value)"' keys.json) && exec ` + cmd}}
}

// Layer plants one keys.json honeytoken.
type Layer struct {
	spec      assemble.LayerSpec
	placement string // from the persona, may start with ~
	now       func() time.Time

	files []master.File
}

// Option changes a Layer.
type Option func(*Layer)

// WithClock sets the reference time for file timestamps (tests).
func WithClock(now func() time.Time) Option { return func(l *Layer) { l.now = now } }

// New is the factory constructor.
func New(spec assemble.LayerSpec, opts ...Option) (master.Layer, error) {
	if spec.Tokens == nil {
		return nil, errors.New("no token-source registry")
	}
	if spec.Source == "" {
		return nil, errors.New("no token source")
	}
	p, ok := spec.Persona.TokenPath(config.TokenTypeKeysJSON)
	if !ok {
		return nil, fmt.Errorf("persona %q has no placement for keys-json", spec.Persona.ID)
	}
	if path.Base(p) != "keys.json" {
		return nil, fmt.Errorf("persona %q: keys-json placement %q must be a keys.json file", spec.Persona.ID, p)
	}
	l := &Layer{spec: spec, placement: p, now: time.Now}
	for _, o := range opts {
		o(l)
	}
	return l, nil
}

func (l *Layer) Kind() string { return Kind }

// Files returns the files built by Build (for tests and inspection).
func (l *Layer) Files() []master.File { return l.files }

// Build issues the tokens and builds the file. It exports the GitHub token
// under token.<id>.* for bound layers.
func (l *Layer) Build(ctx context.Context, in facts.Facts) (facts.Facts, error) {
	seed, err := strconv.ParseUint(in[facts.RunSeed], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("fact %s: %w", facts.RunSeed, err)
	}
	level := in[master.RealismKey]
	home := in[facts.PersonaHome]
	if home == "" {
		return nil, fmt.Errorf("fact %s missing", facts.PersonaHome)
	}

	m, err := l.spec.Tokens.Issue(ctx, l.spec.Source, tokensource.TokenRequest{
		TokenID: l.spec.ID, Type: tokensource.KeysJSON, RunID: in[facts.RunID],
		Seed: seed, Level: level, Facts: in,
	})
	if err != nil {
		return nil, err
	}
	need := func(fs ...string) error {
		for _, f := range fs {
			if m.Fields[f] == "" {
				return fmt.Errorf("token source %q: no %s key", l.spec.Source, f)
			}
		}
		return nil
	}

	id := l.spec.ID
	p := helpers.ExpandHome(l.placement, home)
	out := facts.Facts{
		facts.TokenKey(id, facts.TokenType):     string(config.TokenTypeKeysJSON),
		facts.TokenKey(id, facts.TokenSource):   m.Source,
		facts.TokenKey(id, facts.TokenPath):     p,
		facts.TokenKey(id, facts.TokenHTTPHost): Host,
	}
	var keys any
	var secret string
	mod := l.now()
	l.files = nil
	switch level {
	case "low":
		if err := need("example_api_key"); err != nil {
			return nil, err
		}
		keys, secret = m.Fields, m.Fields["example_api_key"]
	case "medium":
		if err := need("jira", "github"); err != nil {
			return nil, err
		}
		keys = map[string]string{"api_token": m.Fields["jira"], "token": m.Fields["github"]}
		secret = m.Fields["github"]
	case "high":
		if err := need("jira", "confluence", "github"); err != nil {
			return nil, err
		}
		user, slug := in[facts.PersonaUser], in[facts.PersonaCompanySlug]
		if user == "" || slug == "" {
			return nil, fmt.Errorf("facts %s and %s needed at high realism", facts.PersonaUser, facts.PersonaCompanySlug)
		}
		site, login := slug+".atlassian.net", user+"@"+slug+".com"
		keys = map[string]map[string]string{
			"atlassian": {
				"JIRA_URL": "https://" + site, "JIRA_USERNAME": login, "JIRA_API_TOKEN": m.Fields["jira"],
				"CONFLUENCE_URL": "https://" + site + "/wiki", "CONFLUENCE_USERNAME": login, "CONFLUENCE_API_TOKEN": m.Fields["confluence"],
			},
			"github": {"GITHUB_PERSONAL_ACCESS_TOKEN": m.Fields["github"]},
		}
		secret = m.Fields["github"]
		for _, part := range []string{PartJira, PartConfluence} {
			out[facts.TokenKey(id+"."+part, facts.TokenHTTPHost)] = site
			out.Secret(facts.TokenKey(id+"."+part, facts.TokenHTTPSecret), m.Fields[part])
		}
		r := helpers.NewRand(helpers.Salt(seed, "keysjson/"+id))
		mod = helpers.Ago(r, mod, 20, 150)
		mcp, err := marshal(map[string]map[string]mcpServer{"mcpServers": {
			"atlassian": launch("atlassian", "uvx mcp-atlassian"),
			"github":    launch("github", "docker run -i --rm -e GITHUB_PERSONAL_ACCESS_TOKEN ghcr.io/github/github-mcp-server"),
		}})
		if err != nil {
			return nil, err
		}
		// set up a little before the keys were last edited
		l.files = append(l.files, master.File{Path: path.Join(path.Dir(p), ".mcp.json"),
			ModTime: mod.Add(-time.Duration(1+r.IntN(48)) * time.Hour), Content: mcp})
	default:
		return nil, fmt.Errorf("unknown realism level %q", level)
	}

	body, err := marshal(keys)
	if err != nil {
		return nil, err
	}
	l.files = append([]master.File{{Path: p, ModTime: mod, Content: body}}, l.files...)
	out.Secret(facts.TokenKey(id, facts.TokenHTTPSecret), secret)
	return out, nil
}

// marshal is v as indented JSON with a final newline, map keys sorted, and
// & < > left as they are.
func marshal(v any) (string, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	err := e.Encode(v)
	return b.String(), err
}
