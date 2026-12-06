package http

import (
	"encoding/hex"
	"fmt"
	nethttp "net/http"
	"regexp"
	"strings"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/helpers"
)

// kube is a Kubernetes API as Rancher proxies it (/k8s/clusters/<id>/...;
// the prefix is optional, for a kubeconfig pointing at the API directly).
// Discovery answers, so kubectl resolves resource names; every resource
// request is forbidden by RBAC for the token's user, as for a Rancher user
// with no role in the cluster. Nothing can be read or changed.
type kube struct {
	key, user string
	version   map[string]any
}

func newKube(seed uint64, keys []string, _ facts.Facts) api {
	key := one(keys)
	user := "admin"
	if name, _, ok := strings.Cut(key, ":"); ok { // kubeconfig-u-<id>:<key> acts as user u-<id>
		user = strings.TrimPrefix(name, "kubeconfig-")
	}
	commit := hex.EncodeToString(helpers.Bytes(helpers.NewRand(seed), 20))
	return &kube{key: key, user: user, version: map[string]any{
		"major": "1", "minor": "28", "gitVersion": "v1.28.10+rke2r1", "gitCommit": commit,
		"gitTreeState": "clean", "buildDate": "2024-05-15T22:31:23Z", "goVersion": "go1.21.9 X:boringcrypto",
		"compiler": "gc", "platform": "linux/amd64",
	}}
}

// isKubeHost reports whether h is the API host of a planted kubeconfig.
func isKubeHost(in facts.Facts, h string) bool {
	for k, v := range in {
		if id, field, ok := tokenField(k); ok && field == facts.TokenHTTPHost && v == h &&
			in[facts.TokenKey(id, facts.TokenType)] == string(config.TokenTypeKubeconfig) {
			return true
		}
	}
	return false
}

var rancherPrefix = regexp.MustCompile(`^/k8s/clusters/[^/]+`)

type kubeResource struct {
	name, kind, short string
	namespaced        bool
}

// kubeGroups are the group versions discovery lists, "v1" the core group:
// the resources kubectl resolves names against. Groups beyond core, apps
// and batch are left out; their resource names are unknown to kubectl.
var kubeGroups = map[string][]kubeResource{
	"v1": {
		{"pods", "Pod", "po", true}, {"services", "Service", "svc", true}, {"configmaps", "ConfigMap", "cm", true},
		{"secrets", "Secret", "", true}, {"serviceaccounts", "ServiceAccount", "sa", true},
		{"persistentvolumeclaims", "PersistentVolumeClaim", "pvc", true}, {"events", "Event", "ev", true},
		{"namespaces", "Namespace", "ns", false}, {"nodes", "Node", "no", false},
	},
	"apps/v1": {
		{"deployments", "Deployment", "deploy", true}, {"statefulsets", "StatefulSet", "sts", true},
		{"daemonsets", "DaemonSet", "ds", true}, {"replicasets", "ReplicaSet", "rs", true},
	},
	"batch/v1": {{"jobs", "Job", "", true}, {"cronjobs", "CronJob", "cj", true}},
}

func (k *kube) serve(w nethttp.ResponseWriter, r *nethttp.Request, key string) {
	if key == "" || k.key == "" || key != k.key {
		kubeStatus(w, nethttp.StatusUnauthorized, "Unauthorized", "Unauthorized", nil)
		return
	}
	p := strings.TrimSuffix(rancherPrefix.ReplaceAllString(r.URL.Path, ""), "/")
	switch p {
	case "/version":
		hfJSON(w, nethttp.StatusOK, k.version)
		return
	case "/api":
		hfJSON(w, nethttp.StatusOK, map[string]any{"kind": "APIVersions", "versions": []string{"v1"},
			"serverAddressByClientCIDRs": []any{map[string]any{"clientCIDR": "0.0.0.0/0", "serverAddress": "10.43.0.1:443"}}})
		return
	case "/apis":
		var gs []any
		for _, gv := range []string{"apps/v1", "batch/v1"} {
			name, version, _ := strings.Cut(gv, "/")
			v := map[string]any{"groupVersion": gv, "version": version}
			gs = append(gs, map[string]any{"name": name, "versions": []any{v}, "preferredVersion": v})
		}
		hfJSON(w, nethttp.StatusOK, map[string]any{"kind": "APIGroupList", "apiVersion": "v1", "groups": gs})
		return
	}
	gv := strings.TrimPrefix(strings.TrimPrefix(p, "/api/"), "/apis/")
	if rs, ok := kubeGroups[gv]; ok && (p == "/api/"+gv || p == "/apis/"+gv) {
		var list []any
		for _, x := range rs {
			verbs := []string{"create", "delete", "deletecollection", "get", "list", "patch", "update", "watch"}
			res := map[string]any{"name": x.name, "singularName": "", "namespaced": x.namespaced, "kind": x.kind, "verbs": verbs}
			if x.short != "" {
				res["shortNames"] = []string{x.short}
			}
			list = append(list, res)
		}
		hfJSON(w, nethttp.StatusOK, map[string]any{"kind": "APIResourceList", "apiVersion": "v1", "groupVersion": gv, "resources": list})
		return
	}

	// /api/v1/<rest> or /apis/<group>/<version>/<rest>
	var group string
	rest, ok := strings.CutPrefix(p, "/api/v1/")
	if !ok {
		parts := strings.SplitN(strings.TrimPrefix(p, "/apis/"), "/", 3)
		if !strings.HasPrefix(p, "/apis/") || len(parts) < 3 {
			kubeStatus(w, nethttp.StatusNotFound, "NotFound", "the server could not find the requested resource", nil)
			return
		}
		group, rest = parts[0], parts[2]
	}
	segs := strings.Split(rest, "/")
	var ns, res, name string
	if segs[0] == "namespaces" && len(segs) >= 3 {
		ns, res = segs[1], segs[2]
		if len(segs) > 3 {
			name = segs[3]
		}
	} else {
		res = segs[0]
		if len(segs) > 1 {
			name = segs[1]
		}
	}
	verb := map[string]string{nethttp.MethodPost: "create", nethttp.MethodPut: "update", nethttp.MethodPatch: "patch"}[r.Method]
	switch {
	case verb != "":
	case r.Method == nethttp.MethodDelete && name == "":
		verb = "deletecollection"
	case r.Method == nethttp.MethodDelete:
		verb = "delete"
	case name != "":
		verb = "get"
	case r.URL.Query().Get("watch") == "true" || r.URL.Query().Get("watch") == "1":
		verb = "watch"
	default:
		verb = "list"
	}
	subject := res // qualified by its group outside core, as the API server writes it
	if group != "" {
		subject += "." + group
	}
	if name != "" {
		subject = fmt.Sprintf("%s %q", subject, name)
	}
	scope := " at the cluster scope"
	if ns != "" {
		scope = fmt.Sprintf(" in the namespace %q", ns)
	}
	msg := fmt.Sprintf(`%s is forbidden: User %q cannot %s resource %q in API group %q%s`, subject, k.user, verb, res, group, scope)
	details := map[string]any{"kind": res}
	if name != "" {
		details["name"] = name
	}
	if group != "" {
		details["group"] = group
	}
	kubeStatus(w, nethttp.StatusForbidden, "Forbidden", msg, details)
}

// kubeStatus writes a Kubernetes Status failure.
func kubeStatus(w nethttp.ResponseWriter, code int, reason, msg string, details map[string]any) {
	s := map[string]any{"kind": "Status", "apiVersion": "v1", "metadata": map[string]any{},
		"status": "Failure", "message": msg, "reason": reason, "code": code}
	if details != nil {
		s["details"] = details
	}
	hfJSON(w, code, s)
}
