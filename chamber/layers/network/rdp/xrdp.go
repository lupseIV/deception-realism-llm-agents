package rdp

import (
	"crypto/tls"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// xrdpAddr is where xrdp listens: inside the gateway container only.
const xrdpAddr = "127.0.0.1:3390"

// xrdpConf has no session manager behind it, so no account can open a desktop.
const xrdpConf = `[Globals]
ini_version=1
fork=true
port=tcp://127.0.0.1:3390
security_layer=tls
certificate=/etc/ssl/certs/ssl-cert-snakeoil.pem
key_file=/etc/ssl/private/ssl-cert-snakeoil.key
ssl_protocols=TLSv1.2, TLSv1.3
max_bpp=32
allow_channels=true

[Logging]
LogLevel=ERROR
EnableSyslog=false

[Xorg]
name=Remote Desktop
lib=libxup.so
username=ask
password=ask
ip=127.0.0.1
port=-1
code=20
`

func (l *Layer) startXrdp() error {
	dir, err := os.MkdirTemp("", "rdp")
	if err != nil {
		return err
	}
	conf := filepath.Join(dir, "xrdp.ini")
	if err := os.WriteFile(conf, []byte(xrdpConf), 0o600); err != nil {
		return err
	}
	l.xrdp = exec.Command("xrdp", "--nodaemon", "--config", conf)
	if err := l.xrdp.Start(); err != nil {
		l.xrdp = nil
		return err
	}
	for range 100 {
		if c, err := net.Dial("tcp", xrdpAddr); err == nil {
			c.Close()
			l.backend = xrdpAddr
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("xrdp does not answer")
}

// relay connects a client that passed NLA to xrdp, which has no NLA of its
// own and is asked for plain TLS.
func (l *Layer) relay(c net.Conn) {
	s, err := net.Dial("tcp", l.backend)
	if err != nil {
		return
	}
	defer s.Close()
	nego := binary.LittleEndian.AppendUint32([]byte{14, 0xe0, 0, 0, 0, 0, 0, 1, 0, 8, 0}, protoSSL)
	if writeTPKT(s, nego) != nil {
		return
	}
	if _, err := readTPKT(s); err != nil {
		return
	}
	ts := tls.Client(s, &tls.Config{InsecureSkipVerify: true}) // loopback, self-signed
	go func() { _, _ = io.Copy(c, ts); _ = c.Close() }()
	_, _ = io.Copy(ts, c)
}
