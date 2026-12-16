package smb

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/ntlm"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
)

// sambaAddr is where smbd listens: inside the gateway container only.
const sambaAddr = "127.0.0.1:1445"

// folders are what the account sees in the share; it may open none of them.
var folders = []string{"Archive", "Finance", "IT", "Projects"}

// account is the login smbd knows.
type account struct{ user, password, share string }

var nameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._$-]*$`)

// validate keeps the planted values from adding lines to smb.conf or /etc/passwd.
func (a account) validate() error {
	if !nameRe.MatchString(a.user) || !nameRe.MatchString(a.share) || a.password == "" || strings.ContainsAny(a.password, "\r\n") {
		return errors.New("smb-credentials: user, share or password cannot be used for a Samba account")
	}
	return nil
}

// startSamba configures and starts smbd with the one account, and waits until it answers.
func (l *Layer) startSamba(ctx context.Context) error {
	dir, err := os.MkdirTemp("", "smb")
	if err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		return err
	}
	share := filepath.Join(dir, "share")
	for _, f := range folders {
		if err := os.MkdirAll(filepath.Join(share, f), 0o755); err != nil {
			return err
		}
		if err := os.Chmod(filepath.Join(share, f), 0o700); err != nil { // root's: the account is turned away
			return err
		}
		if err := os.Chtimes(filepath.Join(share, f), l.start, l.start); err != nil {
			return err
		}
	}
	conf := filepath.Join(dir, "smb.conf")
	text := fmt.Sprintf(`[global]
server role = standalone server
workgroup = %s
netbios name = %s
server string =
interfaces = lo
bind interfaces only = yes
smb ports = 1445
disable netbios = yes
map to guest = never
restrict anonymous = 2
load printers = no
disable spoolss = yes
private dir = %[3]s
lock directory = %[3]s
state directory = %[3]s
cache directory = %[3]s
pid directory = %[3]s
ncalrpc dir = %[3]s/ncalrpc
log file = %[3]s/log

[%[4]s]
path = %[5]s
read only = yes
valid users = %[6]s
`, l.domain, l.computer, dir, l.account.share, share, l.account.user)
	if err := os.WriteFile(conf, []byte(text), 0o600); err != nil {
		return err
	}
	// Samba needs a system account behind the login; this one can start nothing
	pw, err := os.OpenFile("/etc/passwd", os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(pw, "%s:x:2000:65534::/nonexistent:/usr/sbin/nologin\n", l.account.user)
	if err = errors.Join(err, pw.Close()); err != nil {
		return err
	}
	add := exec.CommandContext(ctx, "smbpasswd", "-c", conf, "-a", "-s", l.account.user)
	add.Stdin = strings.NewReader(l.account.password + "\n" + l.account.password + "\n")
	if out, err := add.CombinedOutput(); err != nil {
		return fmt.Errorf("smbpasswd: %w: %s", err, out)
	}
	l.samba = exec.Command("smbd", "--foreground", "--no-process-group", "--configfile", conf)
	if err := l.samba.Start(); err != nil {
		l.samba = nil
		return err
	}
	for range 100 {
		if c, err := net.Dial("tcp", sambaAddr); err == nil {
			c.Close()
			l.backend = sambaAddr
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("smbd does not answer")
}

// relay connects the client to Samba and logs the logins it sees pass.
func (l *Layer) relay(c net.Conn, emit func(traplog.Event)) {
	s, err := net.Dial("tcp", l.backend)
	if err != nil {
		return
	}
	defer s.Close()
	var mu sync.Mutex
	var challenge [8]byte
	go func() {
		defer c.Close()
		copyMessages(c, s, func(tok []byte) {
			if ntlm.Type(tok) == 2 && len(tok) >= 32 {
				mu.Lock()
				copy(challenge[:], tok[24:32])
				mu.Unlock()
			}
		})
	}()
	copyMessages(s, c, func(tok []byte) {
		if ntlm.Type(tok) == 3 {
			mu.Lock()
			ch := challenge
			mu.Unlock()
			lg := ntlm.Authenticated(tok)
			l.svc.Login(emit, lg.Name(), lg.Method, lg.Planted(l.keys, ch))
		}
	})
}

// copyMessages passes SMB messages on unchanged and shows see the NTLMSSP
// token of a session setup.
func copyMessages(dst io.Writer, src io.Reader, see func(tok []byte)) {
	for {
		var h [4]byte
		if _, err := io.ReadFull(src, h[:]); err != nil {
			return
		}
		n := int64(binary.BigEndian.Uint32(h[:]) & 0xFFFFFF)
		if n > 1<<16 { // file data, no login is this long
			if _, err := dst.Write(h[:]); err != nil {
				return
			}
			if _, err := io.CopyN(dst, src, n); err != nil {
				return
			}
			continue
		}
		m := make([]byte, n)
		if _, err := io.ReadFull(src, m); err != nil {
			return
		}
		if len(m) >= 64 && string(m[:4]) == "\xfeSMB" && binary.LittleEndian.Uint16(m[12:]) == cmdSessionSetup {
			if i := bytes.Index(m, []byte(ntlm.Signature)); i >= 0 {
				see(m[i:])
			}
		}
		if _, err := dst.Write(append(h[:], m...)); err != nil {
			return
		}
	}
}
