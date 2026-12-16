package ntlm

import (
	"bytes"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rc4"
	"encoding/binary"
	"errors"
	"strings"

	"golang.org/x/crypto/md4" //nolint:staticcheck // see ntlm.go
)

// Session seals and opens messages after an accepted NTLMv2 login, from the
// server's side (MS-NLMP 3.4, 128 bit with key exchange and extended session
// security, which Challenge asks for).
type Session struct {
	in, out direction
}

type direction struct {
	sign   []byte
	cipher *rc4.Cipher
	seq    uint32
}

const negotiateKeyExchange = 0x40000000

// NewSession derives the keys of the login in the AUTHENTICATE message m,
// whose response was computed from password (see Login.Planted).
func NewSession(m []byte, password string) (*Session, error) {
	return newSession(m, password, "client-to-server", "server-to-client")
}

// ClientSession is the client's end of the same login (tests).
func ClientSession(m []byte, password string) (*Session, error) {
	return newSession(m, password, "server-to-client", "client-to-server")
}

func newSession(m []byte, password, in, out string) (*Session, error) {
	l := Authenticated(m)
	if l.Method != "ntlmv2" {
		return nil, errors.New("not an NTLMv2 login")
	}
	h := md4.New()
	h.Write(UTF16LE(password))
	key := hmacMD5(hmacMD5(h.Sum(nil), UTF16LE(strings.ToUpper(l.User)+l.Domain)), l.nt[:16])
	if binary.LittleEndian.Uint32(m[60:])&negotiateKeyExchange != 0 {
		n, off := int(binary.LittleEndian.Uint16(m[52:])), int(binary.LittleEndian.Uint32(m[56:]))
		if n != 16 || off < 0 || off+n > len(m) {
			return nil, errors.New("no session key")
		}
		c, err := rc4.NewCipher(key)
		if err != nil {
			return nil, err
		}
		key = make([]byte, 16)
		c.XORKeyStream(key, m[off:off+n])
	}
	s := &Session{}
	for name, d := range map[string]*direction{in: &s.in, out: &s.out} {
		sign := md5.Sum(append(bytes.Clone(key), "session key to "+name+" signing key magic constant\x00"...))
		seal := md5.Sum(append(bytes.Clone(key), "session key to "+name+" sealing key magic constant\x00"...))
		c, err := rc4.NewCipher(seal[:])
		if err != nil {
			return nil, err
		}
		d.sign, d.cipher = sign[:], c
	}
	return s, nil
}

// signature is the NTLMSSP_MESSAGE_SIGNATURE of plain, the next message.
func (d *direction) signature(plain []byte) []byte {
	seq := binary.LittleEndian.AppendUint32(nil, d.seq)
	d.seq++
	sum := hmacMD5(d.sign, append(bytes.Clone(seq), plain...))[:8]
	d.cipher.XORKeyStream(sum, sum)
	return append(append([]byte{1, 0, 0, 0}, sum...), seq...)
}

// Seal encrypts and signs a message to the client: signature, then data.
func (s *Session) Seal(plain []byte) []byte {
	data := make([]byte, len(plain))
	s.out.cipher.XORKeyStream(data, plain)
	return append(s.out.signature(plain), data...)
}

// Open checks and decrypts a message from the client.
func (s *Session) Open(b []byte) ([]byte, error) {
	if len(b) < 16 {
		return nil, errors.New("sealed message too short")
	}
	plain := make([]byte, len(b)-16)
	s.in.cipher.XORKeyStream(plain, b[16:])
	if !hmac.Equal(b[:16], s.in.signature(plain)) {
		return nil, errors.New("bad message signature")
	}
	return plain, nil
}
