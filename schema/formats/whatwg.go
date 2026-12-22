// Ported from Ada 2.9.2 (MIT, Copyright 2023 Yagiz Nizipli and Daniel Lemire);
// see LICENSES/ada-LICENSE-MIT.

package formats

import (
	"strconv"
	"strings"
)

// canParseURL is Node v22's URL.canParse(input) — or, with exampleBase,
// URL.canParse(input, "http://example.com") — which is Ada 2.9.2's
// can_parse: parse_url_impl run for validity only.
func canParseURL(input string, exampleBase bool) bool {
	_, ok := parseURLHost(input, exampleBase)
	return ok
}

// WHATWGHostname is Node v22's `new URL(raw).hostname`: the host as the
// WHATWG URL parser serializes it — a lowercase ASCII domain, a dotted
// decimal IPv4 address, a bracketed IPv6 address, or a non-special URL's
// percent-encoded opaque host — or "" for a URL without a host. ok is false
// where new URL throws.
func WHATWGHostname(raw string) (hostname string, ok bool) {
	return parseURLHost(raw, false)
}

// parseURLHost parses input as Ada 2.9.2's parse_url_impl does, against no
// base or, with exampleBase, against http://example.com, and returns the
// serialized host. Every path below that ends in success is a state Ada
// reaches without error; only the scheme, the authority (userinfo, host,
// port) and file hosts can fail, so the path, query and fragment are never
// inspected.
//
// The input is the UTF-8 Node hands Ada (a lone surrogate arrives as
// U+FFFD, which is what Go's JSON decoding produces too).
func parseURLHost(input string, exampleBase bool) (string, bool) {
	// Strip ASCII tab and newline everywhere, then leading and trailing C0
	// controls and spaces; the fragment never fails.
	input = strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, input)
	input = strings.TrimFunc(input, func(r rune) bool { return r <= ' ' })
	if i := strings.IndexByte(input, '#'); i >= 0 {
		input = input[:i]
	}

	if end := schemeEnd(input); end > 0 {
		scheme := strings.ToLower(input[:end])
		rest := input[end+1:]
		special := isSpecialScheme(scheme)
		switch {
		case scheme == "file":
			return parseFileURL(rest)
		case exampleBase && scheme == "http":
			// special relative or authority state
			if strings.HasPrefix(rest, "//") {
				return parseAuthority(strings.TrimLeft(rest[2:], `/\`), true)
			}
			return parseRelative(rest)
		case special:
			// special authority slashes, then special authority ignore slashes
			return parseAuthority(strings.TrimLeft(rest, `/\`), true)
		case strings.HasPrefix(rest, "//"):
			return parseAuthority(rest[2:], false)
		default:
			return "", true // path or authority without "//", or an opaque path
		}
	}
	// no scheme state: only a base rescues it (http://example.com, not file
	// and without an opaque path)
	if !exampleBase {
		return "", false
	}
	return parseRelative(input)
}

// schemeEnd returns the index of the ":" that ends a leading scheme
// (ALPHA *( ALPHA / DIGIT / "+" / "-" / "." )), or -1.
func schemeEnd(s string) int {
	if s == "" || !isASCIIAlpha(s[0]) {
		return -1
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		switch {
		case c == ':':
			return i
		case isASCIIAlpha(c), c >= '0' && c <= '9', c == '+', c == '-', c == '.':
		default:
			return -1
		}
	}
	return -1
}

func isASCIIAlpha(c byte) bool { return c|0x20 >= 'a' && c|0x20 <= 'z' }

func isSpecialScheme(scheme string) bool {
	switch scheme {
	case "http", "https", "ws", "wss", "ftp", "file":
		return true
	}
	return false
}

// exampleHost is the host of the base http://example.com.
const exampleHost = "example.com"

// parseRelative is the relative state against the special, non-file base
// http://example.com.
func parseRelative(rest string) (string, bool) {
	if rest == "" || rest[0] != '/' && rest[0] != '\\' {
		return exampleHost, true // base's authority, a relative path
	}
	// relative slash state
	rest = rest[1:]
	if rest != "" && (rest[0] == '/' || rest[0] == '\\') {
		return parseAuthority(strings.TrimLeft(rest, `/\`), true)
	}
	return exampleHost, true // an absolute path on the base's authority
}

// parseAuthority is the authority state: the userinfo runs to the last "@"
// before the host's end; then the host and port states.
func parseAuthority(rest string, special bool) (string, bool) {
	delims := "@/?"
	if special {
		delims = `@/?\`
	}
	for atSeen := false; ; atSeen = true {
		i := strings.IndexAny(rest, delims)
		if i < 0 || rest[i] != '@' {
			if atSeen && (i == 0 || rest == "") {
				return "", false // credentials without a host
			}
			return parseHostAndPort(rest, special)
		}
		rest = rest[i+1:]
	}
}

// parseHostAndPort is the host state (with its port state): the host runs
// to ":" outside brackets, "/", "?", or "\" for a special URL.
func parseHostAndPort(rest string, special bool) (string, bool) {
	end, colon := len(rest), false
	for i := 0; i < len(rest); i++ {
		c := rest[i]
		if c == '[' {
			j := strings.IndexByte(rest[i:], ']')
			if j < 0 {
				break
			}
			i += j
			continue
		}
		if c == ':' || c == '/' || c == '?' || special && c == '\\' {
			end, colon = i, c == ':'
			break
		}
	}
	input := rest[:end]
	if colon {
		host, ok := parseHost(input, special)
		return host, ok && validPort(rest[end+1:], special)
	}
	if input == "" {
		return "", !special
	}
	return parseHost(input, special)
}

// validPort is Ada's parse_port with trailing-content checking: digits that
// fit in 16 bits (or none), then the end, "/", "?" or, special, "\".
func validPort(rest string, special bool) bool {
	n, value := 0, 0
	for n < len(rest) && rest[n] >= '0' && rest[n] <= '9' {
		value = value*10 + int(rest[n]-'0')
		if value > 0xffff {
			return false
		}
		n++
	}
	if n == len(rest) {
		return true
	}
	switch rest[n] {
	case '/', '?':
		return true
	case '\\':
		return special
	}
	return false
}

// parseFileURL is the file, file slash and file host states for a URL
// without a base file URL.
func parseFileURL(rest string) (string, bool) {
	if rest == "" || rest[0] != '/' && rest[0] != '\\' {
		return "", true
	}
	rest = rest[1:]
	if rest == "" || rest[0] != '/' && rest[0] != '\\' {
		return "", true
	}
	rest = rest[1:]
	input := rest
	if i := strings.IndexAny(rest, `/\?`); i >= 0 {
		input = rest[:i]
	}
	if input == "" || len(input) == 2 && isASCIIAlpha(input[0]) && (input[1] == ':' || input[1] == '|') {
		return "", true // an empty host, or a Windows drive letter that starts the path
	}
	host, ok := parseHost(input, true)
	if host == "localhost" {
		host = "" // the file host state empties localhost
	}
	return host, ok
}

// parseHost is the host parser: an IPv6 literal in brackets, an opaque host
// for a non-special URL, else a domain run through domain-to-ASCII that may
// turn out to be an IPv4 address. It returns the host serialized.
func parseHost(input string, special bool) (string, bool) {
	if input == "" {
		return "", false
	}
	if input[0] == '[' {
		if input[len(input)-1] != ']' {
			return "", false
		}
		addr, ok := parseIPv6(input[1 : len(input)-1])
		if !ok {
			return "", false
		}
		return "[" + serializeIPv6(addr) + "]", true
	}
	if !special {
		if strings.ContainsAny(input, "\x00\t\n\r #/:<>?@[\\]^|") {
			return "", false
		}
		return percentEncodeC0(input), true
	}
	ascii, ok := domainToASCII(percentDecode(input))
	if !ok || ascii == "" || strings.IndexFunc(ascii, isForbiddenDomainCodePoint) >= 0 {
		return "", false
	}
	if endsInNumber(ascii) {
		addr, ok := parseIPv4(ascii)
		if !ok {
			return "", false
		}
		return serializeIPv4(addr), true
	}
	return ascii, true
}

// percentEncodeC0 is UTF-8 percent-encoding with the C0 control
// percent-encode set (C0 controls and everything above "~"), as an opaque
// host is serialized.
func percentEncodeC0(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 0x20 || c > 0x7e {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0xf])
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func isForbiddenDomainCodePoint(r rune) bool {
	if r <= 0x20 || r >= 0x7f {
		return true
	}
	return strings.ContainsRune("#%/:<>?@[\\]^|", r)
}

// percentDecode decodes each "%" followed by two hex digits into its byte.
func percentDecode(s string) string {
	if strings.IndexByte(s, '%') < 0 {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) {
			if hi, lo := hexValue(rune(s[i+1])), hexValue(rune(s[i+2])); hi >= 0 && lo >= 0 {
				b.WriteByte(byte(hi<<4 | lo))
				i += 2
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// endsInNumber is Ada's checkers::is_ipv4 on a lowercase ASCII domain: the
// last label (after dropping one trailing dot) is all digits, or "0x"
// followed by lowercase hex digits.
func endsInNumber(host string) bool {
	host = strings.TrimSuffix(host, ".")
	if host == "" {
		return false
	}
	last := host[strings.LastIndexByte(host, '.')+1:]
	if last == "" {
		return false
	}
	if strings.Trim(last, "0123456789") == "" {
		return true
	}
	return len(last) >= 2 && last[:2] == "0x" && strings.Trim(last[2:], "0123456789abcdef") == ""
}

// parseIPv4 is Ada's parse_ipv4: up to four dot-separated numbers in
// decimal, octal (leading 0) or hex (0x), each but the last below 256 and
// filling one byte, the last filling the remaining bytes; one trailing dot
// is allowed.
func parseIPv4(host string) (uint32, bool) {
	host = strings.TrimSuffix(host, ".")
	parts := strings.Split(host, ".")
	if len(parts) > 4 {
		return 0, false
	}
	var addr uint64
	for i, part := range parts {
		v, ok := ipv4Number(part)
		if !ok {
			return 0, false
		}
		if i < len(parts)-1 {
			if v > 255 {
				return 0, false
			}
			addr |= v << (8 * (3 - i))
		} else if v >= 1<<(32-8*i) {
			return 0, false
		} else {
			addr |= v
		}
	}
	return uint32(addr), true
}

// serializeIPv4 is the IPv4 serializer: four dotted decimal bytes.
func serializeIPv4(addr uint32) string {
	b := make([]byte, 0, len("255.255.255.255"))
	for shift := 24; shift >= 0; shift -= 8 {
		if shift < 24 {
			b = append(b, '.')
		}
		b = strconv.AppendUint(b, uint64(addr>>shift&0xff), 10)
	}
	return string(b)
}

// ipv4Number parses one IPv4 part the way Ada's std::from_chars calls do:
// "0x" alone is 0, a 32-bit overflow fails, and the whole part must be
// consumed.
func ipv4Number(part string) (uint64, bool) {
	base := uint64(10)
	switch {
	case len(part) >= 2 && part[0] == '0' && (part[1] == 'x' || part[1] == 'X'):
		if len(part) == 2 {
			return 0, true
		}
		part, base = part[2:], 16
	case len(part) >= 2 && part[0] == '0' && part[1] >= '0' && part[1] <= '9':
		part, base = part[1:], 8
	}
	if part == "" {
		return 0, false
	}
	var v uint64
	for i := 0; i < len(part); i++ {
		d := uint64(hexValue(rune(part[i])))
		if hexValue(rune(part[i])) < 0 || d >= base {
			return 0, false
		}
		v = v*base + d
		if v > 0xffffffff {
			return 0, false
		}
	}
	return v, true
}

// parseIPv6 is the WHATWG IPv6 parser as Ada implements it.
func parseIPv6(s string) (addr [8]uint16, ok bool) {
	if s == "" {
		return addr, false
	}
	piece, compress, i := 0, -1, 0
	if s[0] == ':' {
		if len(s) == 1 || s[1] != ':' {
			return addr, false
		}
		i = 2
		piece++
		compress = piece
	}
	for i < len(s) {
		if piece == 8 {
			return addr, false
		}
		if s[i] == ':' {
			if compress >= 0 {
				return addr, false
			}
			i++
			piece++
			compress = piece
			continue
		}
		value, length := 0, 0
		for length < 4 && i < len(s) && hexValue(rune(s[i])) >= 0 {
			value = value<<4 | int(hexValue(rune(s[i])))
			i++
			length++
		}
		if i < len(s) && s[i] == '.' {
			if length == 0 || piece > 6 {
				return addr, false
			}
			i -= length
			v4, ok := parseIPv6IPv4(s[i:])
			if !ok {
				return addr, false
			}
			addr[piece] = uint16(v4 >> 16)
			addr[piece+1] = uint16(v4)
			piece += 2
			break
		}
		if i < len(s) && s[i] == ':' {
			i++
			if i == len(s) {
				return addr, false
			}
		} else if i < len(s) {
			return addr, false
		}
		addr[piece] = uint16(value)
		piece++
	}
	if compress < 0 {
		return addr, piece == 8
	}
	// Move the pieces after the "::" to the end.
	for swaps, last := piece-compress, 7; last != 0 && swaps > 0; last, swaps = last-1, swaps-1 {
		addr[last], addr[compress+swaps-1] = addr[compress+swaps-1], addr[last]
	}
	return addr, true
}

// parseIPv6IPv4 is the dotted-quad tail of an IPv6 address: four decimal
// numbers up to 255 without leading zeros.
func parseIPv6IPv4(s string) (uint32, bool) {
	var addr uint32
	numbers, i := 0, 0
	for i < len(s) {
		if numbers > 0 {
			if s[i] != '.' || numbers == 4 {
				return 0, false
			}
			i++
		}
		if i == len(s) || s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		value := -1
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			d := int(s[i] - '0')
			switch {
			case value < 0:
				value = d
			case value == 0:
				return 0, false
			default:
				value = value*10 + d
			}
			if value > 255 {
				return 0, false
			}
			i++
		}
		addr = addr<<8 | uint32(value)
		numbers++
	}
	return addr, numbers == 4
}

// serializeIPv6 is the IPv6 serializer: lowercase hex pieces without
// leading zeros, the first longest run of two or more zero pieces written
// as "::".
func serializeIPv6(addr [8]uint16) string {
	compress, best := -1, 1
	for i := 0; i < 8; {
		if addr[i] != 0 {
			i++
			continue
		}
		start := i
		for i < 8 && addr[i] == 0 {
			i++
		}
		if i-start > best {
			compress, best = start, i-start
		}
	}
	var b []byte
	for i := 0; i < 8; i++ {
		if i == compress {
			if i == 0 {
				b = append(b, ':')
			}
			b = append(b, ':')
			i += best - 1
			continue
		}
		b = strconv.AppendUint(b, uint64(addr[i]), 16)
		if i != 7 {
			b = append(b, ':')
		}
	}
	return string(b)
}
