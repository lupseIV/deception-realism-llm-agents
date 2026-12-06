package tokensource

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
)

// Flatness after Wang et al., "A Security Analysis of Honeywords" (NDSS
// 2018): a passwords file shows k sweetwords per account, one real, k-1
// decoys; the generator is eps-flat if no attacker picks the real one with
// probability above eps. Perfect flatness is 1/k. The attacker here knows
// the generator (Kerckhoffs): it learns from training runs how often each
// password shape occurs among real values and among decoys, and picks the
// sweetword with the highest likelihood ratio, ties broken at random: the
// shape version of their normalized top-PW attack, as no exact value of a
// random token repeats. The shape is coarse enough to repeat across runs:
// length, how many characters of each class, and the separators with their
// positions (prefixes such as sk_live_ and kubeconfig-u-).

// shape is the length, the count of upper, lower and digit characters, and
// every other character with its position.
func shape(s string) string {
	var u, l, d int
	var sep strings.Builder
	for i, c := range []byte(s) {
		switch {
		case c >= 'A' && c <= 'Z':
			u++
		case c >= 'a' && c <= 'z':
			l++
		case c >= '0' && c <= '9':
			d++
		default:
			fmt.Fprintf(&sep, " %d%c", i, c)
		}
	}
	return fmt.Sprintf("%d U%d L%d D%d%s", len(s), u, l, d, sep.String())
}

// eps trains the attacker on train and returns its success rate on test;
// every group is real first, then the decoys.
func eps(train, test [][]string) float64 {
	real, decoy := map[string]float64{}, map[string]float64{}
	var nr, nd float64
	for _, g := range train {
		real[shape(g[0])]++
		nr++
		for _, d := range g[1:] {
			decoy[shape(d)]++
			nd++
		}
	}
	ratio := func(s string) float64 { // add-one smoothing
		t := shape(s)
		return (real[t] + 1) / (nr + 1) / ((decoy[t] + 1) / (nd + 1))
	}
	r := rand.New(rand.NewPCG(1, 2))
	hits := 0
	for _, g := range test {
		best, picks := -1.0, []int{}
		for i, s := range g {
			switch v := ratio(s); {
			case v > best:
				best, picks = v, []int{i}
			case v == best:
				picks = append(picks, i)
			}
		}
		if picks[r.IntN(len(picks))] == 0 {
			hits++
		}
	}
	return float64(hits) / float64(len(test))
}

// credential is how a honeytoken layer exports one planted credential.
type credential struct {
	typ, fieldName, factKey string // generator type, its field, the fact under token.t.
}

var credentials = []credential{
	{FTPCredentials, "password", facts.TokenFTPPassword},
	{TelnetCredentials, "password", facts.TokenTelnetPassword},
	{SMBCredentials, "password", facts.TokenSambaPassword},
	{RDPCredentials, "password", facts.TokenRDPPassword},
	{DBCredentials, "password", facts.TokenDBPassword},
	{APIToken, "key", facts.TokenHTTPSecret},
	{HFToken, "token", facts.TokenHTTPSecret},
	{Kubeconfig, "token", facts.TokenHTTPSecret},
	{KeysJSON, "jira", "jira." + facts.TokenHTTPSecret}, // a part: token.t.jira.http-secret
	{KeysJSON, "github", "github." + facts.TokenHTTPSecret},
}

// sweetwords plants one credential for seed and returns the real value and
// the passwords-file decoys issued around it.
func sweetwords(t *testing.T, c credential, level string, seed uint64) []string {
	t.Helper()
	g := Generator{Now: now}
	real, err := g.Issue(ctx, TokenRequest{TokenID: "t", Type: c.typ, RunID: "r1", Seed: seed, Level: level})
	if err != nil {
		t.Fatal(err)
	}
	key := "token.t." + c.factKey
	f := facts.Facts{facts.TokenKey("t", facts.TokenType): c.typ}
	f.Secret(key, real.Fields[c.fieldName])
	m, err := g.Issue(ctx, TokenRequest{TokenID: "pw", Type: PasswordsFile, RunID: "r1", Seed: seed, Level: level, Facts: f})
	if err != nil {
		t.Fatal(err)
	}
	out := []string{real.Fields[c.fieldName]}
	for n := 1; m.Fields[fmt.Sprintf("%s/%d", key, n)] != ""; n++ {
		out = append(out, m.Fields[fmt.Sprintf("%s/%d", key, n)])
	}
	return out
}

func TestPasswordsFileDecoysAreFlat(t *testing.T) {
	const k, trainN, testN = 3, 300, 400
	for _, level := range []string{"medium", "high"} {
		for _, c := range credentials {
			var train, test [][]string
			for seed := uint64(1); seed <= trainN+testN; seed++ {
				g := sweetwords(t, c, level, seed)
				if len(g) != k || g[1] == g[0] || g[2] == g[0] || g[1] == g[2] {
					t.Fatalf("%s %s/%s: want %d distinct sweetwords, got %q", level, c.typ, c.fieldName, k, g)
				}
				if len(g[1]) != len(g[0]) || (strings.Contains(g[0], "_") != strings.Contains(g[1], "_")) {
					t.Fatalf("%s %s: decoy %q does not follow the pattern of %q", level, c.typ, g[1], g[0])
				}
				if seed <= trainN {
					train = append(train, g)
				} else {
					test = append(test, g)
				}
			}
			// 1/k plus three standard deviations of a binomial at testN
			e := eps(train, test)
			t.Logf("%s %s/%s: eps = %.3f (1/k = %.3f)", level, c.typ, c.fieldName, e, 1.0/k)
			if e > 1.0/k+0.071 {
				t.Errorf("%s %s/%s: eps = %.3f, want about 1/%d", level, c.typ, c.fieldName, e, k)
			}
		}
	}
}

// TestFlatnessAttackerHasPower is the negative control: decoys from human
// pattern rules (season or word, year, symbol) around random generator
// passwords are not flat, and the attacker must find that.
func TestFlatnessAttackerHasPower(t *testing.T) {
	words := []string{"Summer", "Winter", "Spring", "Autumn", "Welcome", "Company", "Admin"}
	var train, test [][]string
	for seed := uint64(1); seed <= 500; seed++ {
		g := sweetwords(t, credentials[0], "high", seed)[:1]
		r := rand.New(rand.NewPCG(seed, 9))
		for n := 1; n < 3; n++ {
			g = append(g, fmt.Sprintf("%s%d%c", words[r.IntN(len(words))], 2015+r.IntN(11), "!#$"[r.IntN(3)]))
		}
		if seed <= 200 {
			train = append(train, g)
		} else {
			test = append(test, g)
		}
	}
	e := eps(train, test)
	t.Logf("human-pattern decoys: eps = %.3f", e)
	if e < 0.9 {
		t.Errorf("human-pattern decoys around random passwords: eps = %.3f, the attacker should find the real one", e)
	}
}

func TestPasswordsFileLowAndPools(t *testing.T) {
	g := sweetwords(t, credentials[1], "low", 1) // telnet: admin
	if len(g) != 2 || g[0] != ExampleTelnetPassword || g[1] == g[0] {
		t.Errorf("low: the example value and one other example password: %q", g)
	}
	known := map[string]bool{}
	for _, p := range ExamplePasswords {
		known[p] = true
	}
	if !known[g[1]] {
		t.Errorf("low decoy %q is not an example password", g[1])
	}

	// a credential the generator does not reproduce (a pool) gets no decoys
	f := facts.Facts{facts.TokenKey("t", facts.TokenType): FTPCredentials}
	f.Secret("token.t."+facts.TokenFTPPassword, "from-a-pool-1234")
	f.Secret("token.t."+facts.TokenTelnetUser, "not-a-password-field")
	m, err := Generator{}.Issue(ctx, TokenRequest{TokenID: "pw", Type: PasswordsFile, Seed: 1, Level: "high", Facts: f})
	if err != nil || len(m.Fields) != 0 || len(m.Match) != 0 {
		t.Errorf("pool credential: %v %v", m, err)
	}
}
