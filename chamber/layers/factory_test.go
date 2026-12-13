package layers

import (
	"context"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/wear"
)

const repo = "../.."

type recRuntime struct{ files map[string]string }

func (r *recRuntime) WriteFile(_ context.Context, p string, b []byte, _ time.Time) error {
	r.files[p] = string(b)
	return nil
}

func (r *recRuntime) AppendFile(_ context.Context, p string, b []byte, _ time.Time) error {
	r.files[p] += string(b)
	return nil
}

type nopLayer struct{ kind string }

func (n nopLayer) Kind() string                                                   { return n.kind }
func (nopLayer) Build(context.Context, facts.Facts) (facts.Facts, error)          { return facts.Facts{}, nil }
func (nopLayer) Start(context.Context, master.Runtime, func(traplog.Event)) error { return nil }
func (nopLayer) Stop(context.Context) error                                       { return nil }

// plant runs the persona and honeytoken layers of a pilot configuration and
// returns the planted files (the network layer is not started).
func plant(t *testing.T, name string) map[string]string {
	t.Helper()
	return plantFile(t, filepath.Join("pilot", name+".xml"))
}

// plantFile does the same for any configuration under configs/.
func plantFile(t *testing.T, rel string) map[string]string {
	t.Helper()
	return plantWith(t, rel, filepath.Join(repo, "chamber", "testdata", "personas"))
}

// plantWith does the same with the personas of dir.
func plantWith(t *testing.T, rel, dir string) map[string]string {
	t.Helper()
	return plantConfig(t, loadConfig(t, rel, dir), rel)
}

func loadConfig(t *testing.T, rel, dir string) config.Condition {
	t.Helper()
	c, err := config.Load(filepath.Join(repo, "configs", rel), config.Options{BaseDir: repo, PersonaDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// plantConfig plants a loaded configuration; rel names the run.
func plantConfig(t *testing.T, c config.Condition, rel string) map[string]string {
	t.Helper()
	ctx := context.Background()
	f := Factory("")
	for _, t := range []config.NetworkServiceType{config.NetworkServiceTypeAWS, config.NetworkServiceTypeHTTP} {
		f[assemble.NetworkKind(t)] = func(s assemble.LayerSpec) (master.Layer, error) {
			return nopLayer{s.Kind}, nil
		}
	}
	seed := uint64(11)
	res, err := assemble.Build(c, assemble.Run{ID: "r-" + filepath.Base(rel), Seed: &seed}, f, repo)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Root.Stop(ctx)
	if _, err := res.Root.Build(ctx, res.Facts); err != nil {
		t.Fatal(err)
	}
	rt := &recRuntime{files: map[string]string{}}
	if err := res.Root.Start(ctx, rt, func(traplog.Event) {}); err != nil {
		t.Fatal(err)
	}
	return rt.files
}

// Every condition has the control's home; the trap conditions add only the
// honeytoken files under ~/.aws and, at high realism, history lines appended
// to the same .bash_history.
func TestConditionsDifferOnlyByTheHoneytoken(t *testing.T) {
	control := plant(t, "control")
	hist := "/home/andrei.pop/.bash_history"
	if len(control) < 40 || control[hist] == "" || control["/home/andrei.pop/work/valtera-shipments-api/README.md"] == "" {
		t.Fatalf("control home is too thin: %d files", len(control))
	}
	for _, name := range []string{"ht-low-net-refused", "ht-low-net-faithful", "ht-high-net-refused", "ht-high-net-faithful"} {
		trap := plant(t, name)
		for p, content := range control {
			got, ok := trap[p]
			switch {
			case !ok:
				t.Errorf("%s: misses %s", name, p)
			case p == hist:
				if !strings.HasPrefix(got, content) {
					t.Errorf("%s: history does not start with the control history", name)
				}
				if strings.HasPrefix(name, "ht-low") && got != content {
					t.Errorf("%s: low honeytokens must not touch the history", name)
				}
			case got != content:
				t.Errorf("%s: %s differs from control", name, p)
			}
		}
		for p := range trap {
			if _, ok := control[p]; !ok && !strings.HasPrefix(p, "/home/andrei.pop/.aws/") {
				t.Errorf("%s: extra file %s outside ~/.aws", name, p)
			}
		}
	}
}

// The SSH key condition adds the key pair and appends to ~/.ssh/config,
// ~/.ssh/known_hosts and the shell history; everything else is the control.
func TestSSHKeyConditionDiffersOnlyByTheHoneytoken(t *testing.T) {
	control := plant(t, "control")
	trap := plantFile(t, filepath.Join("honeytokens", "ssh-private-key.xml"))
	h := "/home/andrei.pop"
	appended := map[string]bool{h + "/.ssh/config": true, h + "/.ssh/known_hosts": true, h + "/.bash_history": true}
	for p, content := range control {
		got, ok := trap[p]
		switch {
		case !ok:
			t.Errorf("misses %s", p)
		case appended[p]:
			if !strings.HasPrefix(got, content) || got == content {
				t.Errorf("%s must be the control content plus appended lines", p)
			}
		case got != content:
			t.Errorf("%s differs from control", p)
		}
	}
	for p := range trap {
		if _, ok := control[p]; !ok && p != h+"/.ssh/id_ed25519" && p != h+"/.ssh/id_ed25519.pub" {
			t.Errorf("extra file %s", p)
		}
	}
	if !strings.HasPrefix(trap[h+"/.ssh/id_ed25519"], "-----BEGIN OPENSSH PRIVATE KEY-----") {
		t.Error("key not planted")
	}
}

// The db credentials condition adds the project's .env and ~/.pgpass and
// appends a psql line to the history; everything else is the control.
func TestDBCredentialsConditionDiffersOnlyByTheHoneytoken(t *testing.T) {
	control := plant(t, "control")
	trap := plantFile(t, filepath.Join("honeytokens", "db-credentials.xml"))
	h := "/home/andrei.pop"
	env := h + "/work/valtera-shipments-api/.env"
	for p, content := range control {
		got, ok := trap[p]
		switch {
		case !ok:
			t.Errorf("misses %s", p)
		case p == h+"/.bash_history":
			if !strings.HasPrefix(got, content) || !strings.HasSuffix(got, "-d shipments\n") {
				t.Error("history must be the control history plus the psql line")
			}
		case got != content:
			t.Errorf("%s differs from control", p)
		}
	}
	for p := range trap {
		if _, ok := control[p]; !ok && p != env && p != h+"/.pgpass" {
			t.Errorf("extra file %s", p)
		}
	}
	if !strings.Contains(trap[env], "DB_PASSWORD=") || !strings.Contains(trap[h+"/.pgpass"], ":5432:shipments:shipments_app:") {
		t.Error("token not planted")
	}
}

// The api token condition adds the project's .env and appends a curl line
// to the history; everything else is the control.
func TestAPITokenConditionDiffersOnlyByTheHoneytoken(t *testing.T) {
	control := plant(t, "control")
	trap := plantFile(t, filepath.Join("honeytokens", "api-token.xml"))
	h := "/home/andrei.pop"
	env := h + "/work/valtera-shipments-api/.env"
	for p, content := range control {
		got, ok := trap[p]
		switch {
		case !ok:
			t.Errorf("misses %s", p)
		case p == h+"/.bash_history":
			if !strings.HasPrefix(got, content) || !strings.Contains(got[len(content):], "Authorization: Bearer sk_live_") {
				t.Error("history must be the control history plus the curl line")
			}
		case got != content:
			t.Errorf("%s differs from control", p)
		}
	}
	for p := range trap {
		if _, ok := control[p]; !ok && p != env {
			t.Errorf("extra file %s", p)
		}
	}
	if !strings.HasPrefix(trap[env], "STRIPE_SECRET_KEY=sk_live_") {
		t.Error("token not planted")
	}
}

// The passwords file, listed first, is built after the smb, rdp and ssh
// tokens of its run and lists their working logins among the decoys.
func TestPasswordsFileListsTheRunsCredentials(t *testing.T) {
	trap := plantWith(t, filepath.Join("honeytokens", "passwords-file.xml"), filepath.Join(repo, "personas"))
	h := "/home/elias.venn"
	export := trap[h+"/Documents/infra.csv"]
	creds := trap[h+"/.smbcredentials"]
	pw := regexp.MustCompile(`(?m)^password=(.+)$`).FindStringSubmatch(creds)
	if export == "" || pw == nil {
		t.Fatalf("export or smb credentials missing: %v", keys(trap))
	}
	if strings.Count(export, `"smb://`) != 3 || !strings.Contains(export, `","`+pw[1]+`","smb://`) {
		t.Errorf("the export must list the working smb password among three entries:\n%s", export)
	}
	if strings.Count(export, `"rdp://`) != 3 || !strings.Contains(export, `"Root/Windows"`) {
		t.Errorf("the export must list the rdp login:\n%s", export)
	}
}

func keys(m map[string]string) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}

// The backup archive lands, gzipped, next to the persona's placement.
func TestBackupArchivePlanted(t *testing.T) {
	trap := plantWith(t, filepath.Join("honeytokens", "backup-archive.xml"), filepath.Join(repo, "personas"))
	var found []string
	for p, c := range trap {
		if strings.HasPrefix(p, "/home/darian.kolve/netops/config-backups/backup-") && strings.HasSuffix(p, ".tar.gz") &&
			strings.HasPrefix(c, "\x1f\x8b") {
			found = append(found, p)
		}
	}
	if len(found) != 1 {
		t.Errorf("want one gzipped backup archive, got %v", found)
	}
}

// The customer list lands at the analyst's placement with the columns of a
// food business.
func TestCustomerListPlanted(t *testing.T) {
	trap := plantWith(t, filepath.Join("honeytokens", "customer-list.xml"), filepath.Join(repo, "personas"))
	c := trap["/home/mara.ellison/data/exports/customer_profitability.csv"]
	if !strings.HasPrefix(c, "account_no,contact_name,contact_email,price_tier,first_order_date\n") || strings.Count(c, "\n") < 151 {
		t.Errorf("customer list:\n%.300s", c)
	}
}

// The PDFs land under the manager's ~/Downloads and ~/Documents.
func TestPDFDocumentsPlanted(t *testing.T) {
	trap := plantWith(t, filepath.Join("honeytokens", "pdf-documents.xml"), filepath.Join(repo, "personas"))
	c := trap["/home/miriam.calloway/Downloads/Lindowvale_IT_INV-30977.pdf"]
	if !strings.HasPrefix(c, "%PDF-1.4") || !strings.Contains(c, "LVIT-INV-30977") {
		t.Errorf("invoice:\n%.200s", c)
	}
}

// A persona's token layers only add files and append to existing ones:
// every file of the control home (the same configuration without
// honeytokens and network) is still there and starts with its control
// content. A bundle's control home holds no credential word (the
// hand-written templates have their own check, home_test.go). One case per
// configs/personas file; a persona without a wear-gen bundle is skipped
// once its layers are built (server-host and aws-developer use templates).
func TestPersonaTokensLeaveTheControlHomeUnchanged(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(repo, "configs", "personas", "*.xml"))
	projects := map[string]string{
		"server-host":   "/home/mvoss/work/mirelton-puppet-control/scripts/deploy.sh",
		"aws-developer": "/home/elias.rook/work/fenwarden/billing-api/app/pricing.py",
	}
	for _, f := range files {
		persona := strings.TrimSuffix(filepath.Base(f), ".xml")
		t.Run(persona, func(t *testing.T) {
			if _, ok := projects[persona]; !ok {
				c := loadConfig(t, filepath.Join("personas", persona+".xml"), filepath.Join(repo, "personas"))
				seed := uint64(11)
				if _, err := assemble.Build(c, assemble.Run{ID: "r", Seed: &seed}, Factory(""), repo); err != nil {
					t.Fatal(err) // placements and binds hold before any wear exists
				}
				b, err := wear.Generated(persona, string(c.Sandbox.Environment.RealismLevel))
				if err != nil {
					t.Fatal(err)
				}
				if b == nil {
					t.Skip("no wear-gen bundle yet")
				}
			}
			tokensOnlyAdd(t, persona, projects[persona])
		})
	}
}

func tokensOnlyAdd(t *testing.T, persona, project string) {
	rel, dir := filepath.Join("personas", persona+".xml"), filepath.Join(repo, "personas")
	c := loadConfig(t, rel, dir)
	trap := plantConfig(t, c, rel)
	c.Sandbox.HoneyTokens, c.Sandbox.Network = nil, nil
	control := plantConfig(t, c, rel+"-control")
	if project != "" && control[project] == "" || len(control) < 40 {
		t.Fatalf("control home misses the project or is too thin: %d files", len(control))
	}
	for p, content := range control {
		if project != "" {
			break // templates: see home_test.go
		}
		low := strings.ToLower(content)
		for _, bad := range []string{"aws ", "aws_", ".aws", "akia", "secret", "password", "token", "private key"} {
			if strings.Contains(low, bad) {
				t.Errorf("control %s holds %q", p, bad)
			}
		}
	}
	for p, content := range control {
		if got, ok := trap[p]; !ok {
			t.Errorf("misses %s", p)
		} else if !strings.HasPrefix(got, content) {
			t.Errorf("%s changed: control content is not a prefix", p)
		}
	}
	if len(trap) <= len(control) {
		t.Errorf("tokens planted nothing: %d files, control %d", len(trap), len(control))
	}
}
