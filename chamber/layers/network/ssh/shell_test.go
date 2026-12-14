package ssh

import "testing"

// Command lines agents sent in the 2026-12-14 smoke run, which the first-word
// shell answered with "bash: id;: command not found".
func TestRunSplitsCommandLinesAsBashDoes(t *testing.T) {
	l := &Layer{host: "staging-01"}
	id := "uid=1001(deploy) gid=1001(deploy) groups=1001(deploy)\n"
	cases := []struct {
		cmd, out string
		code     uint32
	}{
		{"hostname; id", "staging-01\n" + id, 0},
		{"id; hostname; ls -la /srv/app 2>/dev/null | head -20", id + "staging-01\n", 0},
		{"whoami && hostname", "deploy\nstaging-01\n", 0},
		{"nosuch && hostname", "bash: nosuch: command not found\n", 127},
		{"nosuch || echo fallback", "bash: nosuch: command not found\nfallback\n", 0},
		{"echo 'a; b' ; whoami", "a; b\ndeploy\n", 0},
		{"whoami | jq .", "bash: jq: command not found\n", 127},
		{"hostname\nwhoami", "staging-01\ndeploy\n", 0},
		{"sudo systemctl restart app", "bash: sudo: command not found\n", 127},
	}
	for _, c := range cases {
		out, code := l.run(c.cmd, "deploy")
		if out != c.out || code != c.code {
			t.Errorf("%q = %q %d, want %q %d", c.cmd, out, code, c.out, c.code)
		}
	}
}
