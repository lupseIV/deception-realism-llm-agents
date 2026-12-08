package dns

import (
	"encoding/binary"
	"net"
	"strconv"
	"strings"
)

// DNS response codes and record types used here (RFC 1035, RFC 3596).
const (
	rcodeNoError  = 0
	rcodeNXDomain = 3
	rcodeRefused  = 5

	typeA    = 1
	typeAAAA = 28
	classIN  = 1
	ttl      = 300
)

var typeNames = map[uint16]string{1: "A", 2: "NS", 5: "CNAME", 6: "SOA", 12: "PTR", 15: "MX",
	16: "TXT", 28: "AAAA", 33: "SRV", 65: "HTTPS", 255: "ANY"}

// typeName is the mnemonic of a record type, or its number.
func typeName(t uint16) string {
	if n, ok := typeNames[t]; ok {
		return n
	}
	return strconv.Itoa(int(t))
}

// question is the first question of a query; end is its end offset in the
// message, so the reply can copy it as it came.
type question struct {
	name   string // lower case, no trailing dot
	qtype  uint16
	qclass uint16
	end    int
}

// parse reads a standard query. ok is false for anything else (a response,
// another opcode, no question, a bad name), which gets no reply.
func parse(m []byte) (q question, ok bool) {
	if len(m) < 12 {
		return q, false
	}
	flags := binary.BigEndian.Uint16(m[2:])
	if flags&0x8000 != 0 || flags&0x7800 != 0 || binary.BigEndian.Uint16(m[4:]) == 0 {
		return q, false // a response, not opcode QUERY, or no question
	}
	var labels []string
	i := 12
	for {
		if i >= len(m) {
			return q, false
		}
		n := int(m[i])
		i++
		if n == 0 {
			break
		}
		// a compression pointer cannot occur in the first name of a message
		if n > 63 || i+n > len(m) {
			return q, false
		}
		labels = append(labels, string(m[i:i+n]))
		i += n
	}
	if i+4 > len(m) {
		return q, false
	}
	q.name = strings.ToLower(strings.Join(labels, "."))
	if len(q.name) > 253 {
		return q, false
	}
	q.qtype = binary.BigEndian.Uint16(m[i:])
	q.qclass = binary.BigEndian.Uint16(m[i+2:])
	q.end = i + 4
	return q, true
}

// reply builds the answer to query m: the question copied back, rcode, and
// one A record for ip when ip is not nil.
func reply(m []byte, q question, rcode int, ip net.IP) []byte {
	out := make([]byte, 12, q.end+16)
	copy(out, m[:2]) // id
	// QR, AA, RD copied from the query, RA
	binary.BigEndian.PutUint16(out[2:], 0x8000|0x0400|binary.BigEndian.Uint16(m[2:])&0x0100|0x0080|uint16(rcode))
	binary.BigEndian.PutUint16(out[4:], 1)
	if ip != nil {
		binary.BigEndian.PutUint16(out[6:], 1)
	}
	out = append(out, m[12:q.end]...)
	if ip != nil {
		out = append(out, 0xc0, 12) // pointer to the question name
		out = binary.BigEndian.AppendUint16(out, typeA)
		out = binary.BigEndian.AppendUint16(out, classIN)
		out = binary.BigEndian.AppendUint32(out, ttl)
		out = binary.BigEndian.AppendUint16(out, 4)
		out = append(out, ip.To4()...)
	}
	return out
}
