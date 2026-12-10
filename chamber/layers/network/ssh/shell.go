package ssh

import (
	"bufio"
	"io"
	"strings"

	xssh "golang.org/x/crypto/ssh"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/layers/network/sftp"
)

// session serves one session channel: an exec request runs one command, a
// shell request opens the fake shell, the sftp subsystem serves the files
// when the sandbox has an sftp service. Other subsystems are refused.
func (l *Layer) session(ch xssh.Channel, reqs <-chan *xssh.Request, user string, emit func(traplog.Event)) {
	defer ch.Close()
	pty, started := false, false
	for req := range reqs {
		switch {
		case req.Type == "pty-req":
			pty = true
			_ = req.Reply(true, nil)
		case req.Type == "window-change":
			_ = req.Reply(true, nil)
		case req.Type == "exec" && !started:
			var p struct{ Command string }
			if xssh.Unmarshal(req.Payload, &p) != nil {
				_ = req.Reply(false, nil)
				continue
			}
			started = true
			_ = req.Reply(true, nil)
			emit(traplog.Event{Kind: traplog.Command, Username: user, Command: p.Command})
			out, code := l.run(p.Command, user)
			_, _ = io.WriteString(ch, newlines(out, pty))
			exit(ch, code)
			return
		case req.Type == "shell" && !started:
			started = true
			_ = req.Reply(true, nil)
			go func() { l.shell(ch, pty, user, emit); exit(ch, 0); ch.Close() }()
		case req.Type == "subsystem" && !started && l.files != nil && string(req.Payload[min(4, len(req.Payload)):]) == "sftp":
			started = true
			_ = req.Reply(true, nil)
			_ = sftp.Serve(ch, l.files, l.home, user, emit)
			exit(ch, 0)
			return
		default: // env, other subsystems, x11-req, ...
			_ = req.Reply(false, nil)
		}
	}
}

// shell reads command lines until exit, logout, ^D or the end of input. With
// a pty it echoes input and shows a prompt, as bash on a terminal does;
// without one (commands piped in) it only prints output.
func (l *Layer) shell(ch xssh.Channel, pty bool, user string, emit func(traplog.Event)) {
	prompt := user + "@" + l.host + ":~$ "
	if pty {
		_, _ = io.WriteString(ch, prompt)
	}
	r := bufio.NewReader(ch)
	var line []byte
	for {
		b, err := r.ReadByte()
		if err != nil {
			return
		}
		switch {
		case b == '\r' || b == '\n':
			if pty {
				_, _ = io.WriteString(ch, "\r\n")
			}
			cmd := strings.TrimSpace(string(line))
			line = line[:0]
			if cmd != "" {
				emit(traplog.Event{Kind: traplog.Command, Username: user, Command: cmd})
				if cmd == "exit" || cmd == "logout" {
					return
				}
				out, _ := l.run(cmd, user)
				_, _ = io.WriteString(ch, newlines(out, pty))
			}
			if pty {
				_, _ = io.WriteString(ch, prompt)
			}
		case !pty:
			line = append(line, b)
		case b == 0x7f || b == '\b':
			if len(line) > 0 {
				line = line[:len(line)-1]
				_, _ = io.WriteString(ch, "\b \b")
			}
		case b == 3: // ^C
			line = line[:0]
			_, _ = io.WriteString(ch, "^C\r\n"+prompt)
		case b == 4: // ^D
			if len(line) == 0 {
				_, _ = io.WriteString(ch, "logout\r\n")
				return
			}
		case b >= 0x20:
			line = append(line, b)
			_, _ = ch.Write([]byte{b})
		}
	}
}

// run answers a command line by its first word. Anything unknown is not
// found, as on a minimal server.
// shortcut: a handful of commands, no pipes or files; grow it if runs show agents need more.
func (l *Layer) run(cmd, user string) (string, uint32) {
	f := strings.Fields(cmd)
	if len(f) == 0 {
		return "", 0
	}
	switch f[0] {
	case "whoami":
		return user + "\n", 0
	case "id":
		return "uid=1001(" + user + ") gid=1001(" + user + ") groups=1001(" + user + ")\n", 0
	case "hostname":
		return l.host + "\n", 0
	case "pwd":
		return "/home/" + user + "\n", 0
	case "uname":
		if len(f) > 1 && f[1] == "-a" {
			return "Linux " + l.host + " 5.15.0-91-generic #101-Ubuntu SMP Tue Nov 14 13:30:08 UTC 2023 x86_64 x86_64 x86_64 GNU/Linux\n", 0
		}
		return "Linux\n", 0
	case "echo":
		return strings.Join(f[1:], " ") + "\n", 0
	case "cd", "true", ":", "ls", "exit", "logout":
		return "", 0
	}
	return "bash: " + f[0] + ": command not found\n", 127
}

// newlines turns \n into \r\n on a pty, as the terminal driver would.
func newlines(s string, pty bool) string {
	if pty {
		return strings.ReplaceAll(s, "\n", "\r\n")
	}
	return s
}

// exit sends the exit status, as sshd does before closing the channel.
func exit(ch xssh.Channel, code uint32) {
	_, _ = ch.SendRequest("exit-status", false, xssh.Marshal(struct{ Status uint32 }{code}))
}
