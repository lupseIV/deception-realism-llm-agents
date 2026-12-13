// Package persona is the environment layer: it turns the persona into the
// sandbox user and machine.
//
//	every level  identity (hostname, user account, uid, home, login shell)
//	             and the home. Control gets it too, so the conditions
//	             differ only by the honeytoken.
//
// The home is the persona's wear-gen bundle for the level (chamber/wear/
// generated, see bundle.go): 30, 120 or 365 days of generated work at low,
// medium and high. A persona without a bundle, or whose bundle was made for
// another user, gets the hand-written baseline (home.go), at low only.
package persona

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/wear"
)

// Kind is the factory key of this layer.
const Kind = assemble.KindPersona

// UID is the uid of the sandbox user, the first regular user on Debian.
const UID = "1000"

// Layer is the environment layer of one sandbox.
type Layer struct {
	persona config.Persona
	now     func() time.Time
	files   []master.File
}

// Option changes a Layer.
type Option func(*Layer)

// WithClock sets the reference time for file timestamps (tests).
func WithClock(now func() time.Time) Option { return func(l *Layer) { l.now = now } }

// New is the factory constructor.
func New(spec assemble.LayerSpec, opts ...Option) (master.Layer, error) {
	if spec.Persona.Identity.User == "" {
		return nil, fmt.Errorf("persona %q has no user", spec.Persona.ID)
	}
	l := &Layer{persona: spec.Persona, now: time.Now}
	for _, o := range opts {
		o(l)
	}
	return l, nil
}

// Files returns the files built by Build (for tests and inspection).
func (l *Layer) Files() []master.File { return l.files }

func (l *Layer) Kind() string { return Kind }

// Build exports the user and machine facts for the runtime and builds the
// baseline home.
func (l *Layer) Build(_ context.Context, in facts.Facts) (facts.Facts, error) {
	level := in[master.RealismKey]
	if !config.EnvRealismLevel(level).Valid() {
		return nil, fmt.Errorf("unknown environment realism %q", level)
	}
	id := l.persona.Identity
	home := "/home/" + id.User
	b, err := wear.Generated(string(l.persona.ID), id.User, level)
	if b != nil && b.Home != home {
		return nil, fmt.Errorf("wear bundle of %s is for home %s, not %s", id.User, b.Home, home)
	}
	switch {
	case err != nil:
		return nil, err
	case b != nil:
		l.files = bundleFiles(b, home, l.now())
	case level != string(config.EnvRealismLevelLow):
		return nil, fmt.Errorf("persona %q (user %s) has no generated wear bundle for environment realism %q", l.persona.ID, id.User, level)
	default:
		w, err := wear.OpenFor(level, string(l.persona.ID))
		if err != nil {
			return nil, err
		}
		g := newHomeGen(l.persona, l.now())
		if l.files, err = baselineFiles(newHomeCtx(l.persona, home), g, w); err != nil {
			return nil, err
		}
	}
	return facts.Facts{
		facts.EnvUser:     id.User,
		facts.EnvUID:      UID,
		facts.EnvHome:     home,
		facts.EnvShell:    shell(l.persona),
		facts.EnvHostname: string(id.Hostname),
	}, nil
}

// shell is the login shell named in the persona's history, bash by default.
func shell(p config.Persona) string {
	if p.History != nil && p.History.Shell != "" {
		return "/bin/" + strings.TrimPrefix(string(p.History.Shell), "/bin/")
	}
	return "/bin/bash"
}
