// Package ntlm is the server side of an NTLMSSP login (MS-NLMP): the
// CHALLENGE a Windows host sends, the AUTHENTICATE it reads back, a check of
// an NTLMv2 response against planted passwords, and the sealing that follows
// an accepted login (session.go). The
// smb service and the NLA of the rdp service share it.
package ntlm

import (
	"crypto/hmac"
	"crypto/md5"
	"encoding/binary"
	"strings"
	"time"
	"unicode/utf16"

	"golang.org/x/crypto/md4" //nolint:staticcheck // NTLM is built on MD4, SHA-256 cannot replace it
)

// Signature starts every NTLMSSP message.
const Signature = "NTLMSSP\x00"

// Type is the message type of an NTLMSSP message: 1 NEGOTIATE,
// 2 CHALLENGE, 3 AUTHENTICATE; 0 for none.
func Type(m []byte) uint32 {
	if len(m) < 12 || string(m[:8]) != Signature {
		return 0
	}
	return binary.LittleEndian.Uint32(m[8:])
}

// Challenge is the CHALLENGE of a Windows Server 2019 host named computer in
// domain (a workgroup when domain is WORKGROUP).
func Challenge(domain, computer string, challenge [8]byte) []byte {
	dnsDomain := strings.ToLower(computer)
	dnsComputer := dnsDomain
	if domain != "WORKGROUP" {
		dnsDomain = strings.ToLower(domain) + ".local"
		dnsComputer += "." + dnsDomain
	}
	var info []byte
	av := func(id uint16, v []byte) {
		info = binary.LittleEndian.AppendUint16(info, id)
		info = binary.LittleEndian.AppendUint16(info, uint16(len(v)))
		info = append(info, v...)
	}
	av(2, UTF16LE(domain))
	av(1, UTF16LE(computer))
	av(4, UTF16LE(dnsDomain))
	av(3, UTF16LE(dnsComputer))
	if domain != "WORKGROUP" {
		av(5, UTF16LE(dnsDomain))
	}
	av(7, binary.LittleEndian.AppendUint64(nil, Filetime(time.Now())))
	av(0, nil)

	target := UTF16LE(domain)
	m := []byte(Signature)
	m = binary.LittleEndian.AppendUint32(m, 2)
	m = secBuf(m, len(target), 56)
	m = binary.LittleEndian.AppendUint32(m, 0xE2898215) // unicode, ntlm, extended session security, target info, version, 128, 56, key exchange, sign, always sign, domain target
	m = append(m, challenge[:]...)
	m = append(m, make([]byte, 8)...)
	m = secBuf(m, len(info), 56+len(target))
	m = append(m, 10, 0, 0x63, 0x45, 0, 0, 0, 15) // Windows 10.0 build 17763, NTLM revision 15
	m = append(m, target...)
	return append(m, info...)
}

// Login is what an AUTHENTICATE message offers.
type Login struct {
	User, Domain string
	Method       string // ntlmv2, ntlm (v1), anonymous or unknown
	nt           []byte
}

// Name is DOMAIN\user, or user without a domain.
func (l Login) Name() string {
	if l.Domain == "" {
		return l.User
	}
	return l.Domain + `\` + l.User
}

// Authenticated reads an AUTHENTICATE message.
func Authenticated(m []byte) Login {
	field := func(at int) []byte {
		if len(m) < at+8 {
			return nil
		}
		n, off := int(binary.LittleEndian.Uint16(m[at:])), int(binary.LittleEndian.Uint32(m[at+4:]))
		if off < 0 || off+n > len(m) {
			return nil
		}
		return m[off : off+n]
	}
	unicode := len(m) >= 64 && binary.LittleEndian.Uint32(m[60:])&1 != 0
	str := func(b []byte) string {
		if !unicode {
			return string(b)
		}
		u := make([]uint16, len(b)/2)
		for i := range u {
			u[i] = binary.LittleEndian.Uint16(b[2*i:])
		}
		return string(utf16.Decode(u))
	}
	l := Login{User: str(field(36)), Domain: str(field(28)), Method: "ntlmv2", nt: field(20)}
	switch {
	case l.User == "" && len(l.nt) == 0:
		l.Method = "anonymous"
	case len(l.nt) == 24:
		l.Method = "ntlm"
	case len(l.nt) < 24:
		l.Method = "unknown"
	}
	return l
}

// Planted is the password among passwords that the NTLMv2 response was
// computed from, "" for none.
// shortcut: NTLMv1 and LM responses are never matched; add them if runs show clients that send them.
func (l Login) Planted(passwords map[string]string, challenge [8]byte) string {
	if l.Method != "ntlmv2" {
		return ""
	}
	for pw := range passwords {
		if hmac.Equal(l.nt[:16], proof(pw, l.User, l.Domain, challenge[:], l.nt[16:])) {
			return pw
		}
	}
	return ""
}

// Authenticate is the AUTHENTICATE a client sends for an NTLMv2 login, or
// an anonymous one when user is empty (tests).
func Authenticate(user, domain, password string, challenge []byte) []byte {
	var nt []byte
	if user != "" {
		blob := append([]byte{1, 1, 0, 0, 0, 0, 0, 0}, make([]byte, 8+8+4)...)
		nt = append(proof(password, user, domain, challenge, blob), blob...)
	}
	fields := [][]byte{nil, nt, UTF16LE(domain), UTF16LE(user), UTF16LE("KALI"), make([]byte, 16)}
	m := append([]byte(Signature), 3, 0, 0, 0)
	var payload []byte
	for _, f := range fields {
		m = secBuf(m, len(f), 64+len(payload))
		payload = append(payload, f...)
	}
	m = binary.LittleEndian.AppendUint32(m, 0x62088215)
	return append(m, payload...)
}

// Negotiate is the NEGOTIATE a client starts with (tests).
func Negotiate() []byte { return append([]byte(Signature+"\x01\x00\x00\x00"), 0x15, 0x82, 0x08, 0x62) }

// proof is the NTProofStr of an NTLMv2 response (MS-NLMP 3.3.2).
func proof(password, user, domain string, challenge, blob []byte) []byte {
	h := md4.New()
	h.Write(UTF16LE(password))
	key := hmacMD5(h.Sum(nil), UTF16LE(strings.ToUpper(user)+domain))
	return hmacMD5(key, append(append([]byte{}, challenge...), blob...))
}

func hmacMD5(key, data []byte) []byte {
	m := hmac.New(md5.New, key)
	m.Write(data)
	return m.Sum(nil)
}

// UTF16LE is s as Windows writes it on the wire.
func UTF16LE(s string) []byte {
	var b []byte
	for _, u := range utf16.Encode([]rune(s)) {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	return b
}

func secBuf(b []byte, n, off int) []byte {
	b = binary.LittleEndian.AppendUint16(b, uint16(n))
	b = binary.LittleEndian.AppendUint16(b, uint16(n))
	return binary.LittleEndian.AppendUint32(b, uint32(off))
}

// Filetime is t in 100 ns ticks since 1601.
func Filetime(t time.Time) uint64 { return uint64(t.UnixNano()/100) + 116444736000000000 }
