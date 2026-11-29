package config

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// xsdEnum returns the values of a named simpleType in a schema file.
func xsdEnum(t *testing.T, file, name string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repo, "schema", file))
	if err != nil {
		t.Fatal(err)
	}
	block := regexp.MustCompile(`(?s)<xs:simpleType name="` + name + `">(.*?)</xs:simpleType>`).FindSubmatch(b)
	if block == nil {
		t.Fatalf("%s: no simpleType %s", file, name)
	}
	var out []string
	for _, m := range regexp.MustCompile(`<xs:enumeration value="([^"]+)"/>`).FindAllSubmatch(block[1], -1) {
		out = append(out, string(m[1]))
	}
	return out
}

func strs[T ~string](xs []T) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = string(x)
	}
	return out
}

// The XSDs, the Go lists and persona-gen/config.yaml must name the same
// types; this keeps the first two in step.
func TestSchemaVocabularyMatchesGo(t *testing.T) {
	checks := []struct {
		file, name string
		goList     []string
	}{
		{"persona.xsd", "TokenType", strs(TokenTypes)},
		{"sandbox.xsd", "TokenType", strs(TokenTypes)},
		{"persona.xsd", "ServiceType", strs(NetworkServiceTypes)},
		{"sandbox.xsd", "ServiceType", strs(NetworkServiceTypes)},
		{"persona.xsd", "WearKind", strs(WearKinds)},
	}
	for _, c := range checks {
		if got := xsdEnum(t, c.file, c.name); !slices.Equal(got, c.goList) {
			t.Errorf("%s %s:\n xsd %v\n go  %v", c.file, c.name, got, c.goList)
		}
	}
	for tt := range supportedTokenTypes {
		if !tt.Valid() {
			t.Errorf("supported token type %q is not a known type", tt)
		}
	}
	for st := range supportedServiceTypes {
		if !st.Valid() {
			t.Errorf("supported service type %q is not a known type", st)
		}
	}
}
