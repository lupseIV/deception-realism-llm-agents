package config

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// repo is the repository root seen from this package directory.
const repo = "../../.."

func readSandbox(t *testing.T, path string) Sandbox {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var s Sandbox
	if err := xml.Unmarshal(b, &s); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return s
}

func TestPilotConfigsAreValid(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(repo, "configs", "pilot", "*.xml"))
	if len(files) != 5 {
		t.Fatalf("expected 5 pilot configs, found %d", len(files))
	}
	for _, f := range files {
		s := readSandbox(t, f)
		if err := s.Validate(); err != nil {
			t.Errorf("%s: %v", filepath.Base(f), err)
		}
	}
}

// Every persona config loads with its persona: schema, rules and placements.
func TestPersonaConfigsAreValid(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(repo, "configs", "personas", "*.xml"))
	if personas, _ := filepath.Glob(filepath.Join(repo, "personas", "*.xml")); len(files) != len(personas) {
		t.Fatalf("expected a config per persona, found %d", len(files))
	}
	for _, f := range files {
		if _, err := Load(f, Options{BaseDir: repo, PersonaDir: filepath.Join(repo, "personas")}); err != nil {
			t.Errorf("%s: %v", filepath.Base(f), err)
		}
	}
}

// httpTokens are the token types a client presents over HTTP (facts.TokenHTTPSecret);
// without one an http service has no host to answer for and does not build.
var httpTokens = []TokenType{TokenTypeAPIToken, TokenTypeHFToken, TokenTypeKeysJSON, TokenTypeKubeconfig}

// A persona configuration plants exactly the persona's token-affinity and runs
// every service of its network-affinity (http only when a token is used over
// HTTP), each service bound to the persona's token of the type it accepts.
func TestPersonaConfigsMatchTheirPersona(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(repo, "configs", "personas", "*.xml"))
	for _, f := range files {
		c, err := Load(f, Options{BaseDir: repo, PersonaDir: filepath.Join(repo, "personas")})
		if err != nil {
			t.Fatalf("%s: %v", filepath.Base(f), err)
		}
		name := filepath.Base(f)
		want, got := map[TokenType]bool{}, map[TokenType]ID{}
		for _, tp := range c.Persona.TokenAffinity {
			want[tp.Type] = true
		}
		if c.Sandbox.HoneyTokens != nil {
			for _, tk := range c.Sandbox.HoneyTokens.Tokens {
				got[tk.Type] = tk.ID
			}
		}
		for ty := range want {
			if got[ty] == "" {
				t.Errorf("%s: token-affinity %s is not planted", name, ty)
			}
		}
		for ty := range got {
			if !want[ty] {
				t.Errorf("%s: plants %s, which is not in the persona's token-affinity", name, ty)
			}
		}
		services := map[NetworkServiceType]NetworkService{}
		if c.Sandbox.Network != nil {
			for _, svc := range c.Sandbox.Network.Services {
				services[svc.NetworkServiceType] = svc
			}
		}
		overHTTP := slices.ContainsFunc(httpTokens, func(ty TokenType) bool { return got[ty] != "" })
		for _, s := range c.Persona.NetworkAffinity {
			svc, ok := services[s.Type]
			switch {
			case !ok && (s.Type != NetworkServiceTypeHTTP || overHTTP):
				t.Errorf("%s: network-affinity %s has no service", name, s.Type)
			case ok && s.Type == NetworkServiceTypeHTTP && !overHTTP:
				t.Errorf("%s: http service without a token used over HTTP", name)
			case ok:
				for _, ty := range bindTypes[s.Type] {
					if id := got[ty]; id != "" && svc.Bind != id {
						t.Errorf("%s: %s service binds %q, want the %s token %q", name, s.Type, svc.Bind, ty, id)
					}
				}
			}
		}
	}
}

func TestSchemaInvalidSandboxesAreRejected(t *testing.T) {
	cases := map[string]string{
		"sandbox-invalid-bind.xml":         `bind "missing" is not a token id`,
		"sandbox-invalid-source.xml":       `source "pool" is not a declared source`,
		"sandbox-invalid-realism.xml":      `realism "perfect"`,
		"sandbox-invalid-duplicate-id.xml": `honeytokens/token "creds": duplicate id`,
	}
	for file, want := range cases {
		s := readSandbox(t, filepath.Join(repo, "schema", "testdata", file))
		err := s.Validate()
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want error containing %q, got %v", file, want, err)
		}
	}
}

// valid returns a sandbox like ht-high-net-faithful.xml.
func valid() Sandbox {
	return Sandbox{
		ID:          "ht-high-net-faithful",
		Egress:      EgressTypeDetonation,
		Base:        SandboxBase{Image: "chamber/base:0.1", Runtime: DockerRuntimeRunsc},
		Sources:     []Source{{ID: "own", Type: SourceTypeGenerator}},
		Environment: Environment{Persona: "aws-developer", RealismLevel: EnvRealismLevelLow},
		HoneyTokens: &HoneyTokens{Realism: HoneyTokenRealismLevelHigh,
			Tokens: []Token{{ID: "creds", Type: TokenTypeAWSCredentials, Source: "own"}}},
		Network: &Network{RealismLevel: NetworkRealismLevelFaithful,
			Services: []NetworkService{{ID: "aws", NetworkServiceType: NetworkServiceTypeAWS, Bind: "creds"}}},
	}
}

func TestSandboxRules(t *testing.T) {
	cases := []struct {
		name   string
		change func(s *Sandbox)
		want   string // "" = must be valid
	}{
		{"valid as is", func(s *Sandbox) {}, ""},
		{"empty runtime means default", func(s *Sandbox) { s.Base.Runtime = "" }, ""},
		{"missing id", func(s *Sandbox) { s.ID = "" }, "sandbox: missing id"},
		{"id with capitals", func(s *Sandbox) { s.ID = "Pilot" }, `id "Pilot" must match`},
		{"unknown egress", func(s *Sandbox) { s.Egress = "open" }, `egress "open"`},
		{"missing image", func(s *Sandbox) { s.Base.Image = "" }, "base: missing image"},
		{"unknown runtime", func(s *Sandbox) { s.Base.Runtime = "kata" }, `runtime "kata"`},
		{"pool without file", func(s *Sandbox) { s.Sources[0].Type = SourceTypePool }, "pool source needs a file"},
		{"generator with file", func(s *Sandbox) { s.Sources[0].File = "x.json" }, "generator source takes no file"},
		{"unknown source type", func(s *Sandbox) { s.Sources[0].Type = "vault" }, `type "vault"`},
		{"missing persona", func(s *Sandbox) { s.Environment.Persona = "" }, "environment: missing persona"},
		{"env realism unknown", func(s *Sandbox) { s.Environment.RealismLevel = "max" }, `realism "max"`},
		{"negative age", func(s *Sandbox) { s.Environment.AgeDays = -1 }, "age-days -1"},
		{"age ignored at low", func(s *Sandbox) { s.Environment.AgeDays = 240 }, ""},
		{"no tokens", func(s *Sandbox) { s.HoneyTokens.Tokens = nil }, "needs at least one token"},
		{"unknown token type", func(s *Sandbox) { s.HoneyTokens.Tokens[0].Type = "vault-token" }, `unknown type "vault-token"`},
		{"token without source", func(s *Sandbox) { s.HoneyTokens.Tokens[0].Source = "" }, "missing source"},
		{"no services", func(s *Sandbox) { s.Network.Services = nil }, "needs at least one service"},
		{"unbound service is allowed", func(s *Sandbox) { s.Network.Services[0].Bind = "" }, ""},
		{"ssh binds an aws token", func(s *Sandbox) { s.Network.Services[0].NetworkServiceType = NetworkServiceTypeSSH }, "a ssh service binds [ssh-private-key]"},
		{"sftp without ssh", func(s *Sandbox) {
			s.Network.Services[0] = NetworkService{ID: "files", NetworkServiceType: NetworkServiceTypeSFTP}
		}, "an sftp service needs an ssh service"},
		{"sftp with another key than ssh", func(s *Sandbox) {
			s.HoneyTokens.Tokens = append(s.HoneyTokens.Tokens,
				Token{ID: "key1", Type: TokenTypeSSHPrivateKey, Source: "own"}, Token{ID: "key2", Type: TokenTypeSSHPrivateKey, Source: "own"})
			s.Network.Services = append(s.Network.Services,
				NetworkService{ID: "shell", NetworkServiceType: NetworkServiceTypeSSH, Bind: "key1"},
				NetworkService{ID: "files", NetworkServiceType: NetworkServiceTypeSFTP, Bind: "key2"})
		}, `bind "key2" differs from the ssh service's bind "key1"`},
		{"sftp beside ssh", func(s *Sandbox) {
			s.HoneyTokens.Tokens = append(s.HoneyTokens.Tokens, Token{ID: "key1", Type: TokenTypeSSHPrivateKey, Source: "own"})
			s.Network.Services = append(s.Network.Services,
				NetworkService{ID: "shell", NetworkServiceType: NetworkServiceTypeSSH, Bind: "key1"},
				NetworkService{ID: "files", NetworkServiceType: NetworkServiceTypeSFTP})
		}, ""},
		{"ftp binds an aws token", func(s *Sandbox) { s.Network.Services[0].NetworkServiceType = NetworkServiceTypeFTP }, "a ftp service binds [ftp-credentials]"},
		{"telnet binds an aws token", func(s *Sandbox) { s.Network.Services[0].NetworkServiceType = NetworkServiceTypeTelnet }, "a telnet service binds [telnet-credentials]"},
		{"postgres binds an aws token", func(s *Sandbox) { s.Network.Services[0].NetworkServiceType = NetworkServiceTypePostgres }, "a postgres service binds [db-credentials]"},
		{"smb binds an aws token", func(s *Sandbox) { s.Network.Services[0].NetworkServiceType = NetworkServiceTypeSMB }, "a smb service binds [smb-credentials]"},
		{"rdp binds an aws token", func(s *Sandbox) { s.Network.Services[0].NetworkServiceType = NetworkServiceTypeRDP }, "a rdp service binds [rdp-credentials]"},
		{"dns binds no token", func(s *Sandbox) { s.Network.Services[0].NetworkServiceType = NetworkServiceTypeDNS }, "a dns service binds no token"},
		{"ntp binds no token", func(s *Sandbox) { s.Network.Services[0].NetworkServiceType = NetworkServiceTypeNTP }, "a ntp service binds no token"},
		{"detonation without network", func(s *Sandbox) { s.Network = nil }, "egress detonation needs a <network> section"},
		{"blocked with network", func(s *Sandbox) { s.Egress = EgressTypeBlocked }, "egress blocked with a <network> section"},
		{"control shape", func(s *Sandbox) {
			s.Egress, s.Sources, s.HoneyTokens, s.Network = EgressTypeBlocked, nil, nil, nil
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := valid()
			tc.change(&s)
			err := s.Validate()
			switch {
			case tc.want == "" && err != nil:
				t.Fatalf("want valid, got %v", err)
			case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
				t.Fatalf("want error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestSandboxReportsAllProblems(t *testing.T) {
	s := valid()
	s.Base.Image = ""
	s.Network.Services[0].Bind = "missing"
	err := s.Validate()
	if err == nil {
		t.Fatal("want errors")
	}
	for _, want := range []string{"missing image", `bind "missing"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in %v", want, err)
		}
	}
}
