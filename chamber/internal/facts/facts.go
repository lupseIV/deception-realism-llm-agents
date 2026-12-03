// Package facts holds the key-value data that layers export to the layers
// built after them (user, company, paths, token ids, bucket names).
package facts

import (
	"sort"
	"strings"
)

// Facts maps a key such as "persona.user" or "token.creds.bucket" to a value.
type Facts map[string]string

// Merge returns a new Facts with the entries of f overwritten by o.
func (f Facts) Merge(o Facts) Facts {
	out := make(Facts, len(f)+len(o))
	for k, v := range f {
		out[k] = v
	}
	for k, v := range o {
		out[k] = v
	}
	return out
}

// secretMark prefixes the marker Secret stores next to a secret fact. It is
// kept in the map so Merge carries it along, and Keys leaves it out.
const secretMark = "secret:"

// Secret stores a value that must not leave the chamber: chamber facts does
// not print it, so it never reaches the harness. The exporting layer knows
// which of its facts are secret; readers only ask IsSecret.
func (f Facts) Secret(k, v string) {
	f[k] = v
	f[secretMark+k] = ""
}

// IsSecret reports whether k was stored with Secret.
func (f Facts) IsSecret(k string) bool {
	_, ok := f[secretMark+k]
	return ok
}

// Keys returns the keys in sorted order, without the secret markers.
func (f Facts) Keys() []string {
	ks := make([]string, 0, len(f))
	for k := range f {
		if !strings.HasPrefix(k, secretMark) {
			ks = append(ks, k)
		}
	}
	sort.Strings(ks)
	return ks
}
