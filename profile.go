package crawler

import (
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type AllURLs struct{}

func (AllURLs) ShouldCrawl(string) bool { return true }

type InternalURLs struct {
	BaseURL           string
	MatchWWW          bool
	IncludeSubdomains bool
}

func (p InternalURLs) ShouldCrawl(raw string) bool {
	b, e := url.Parse(p.BaseURL)
	if e != nil {
		return false
	}
	u, e := url.Parse(raw)
	if e != nil {
		return false
	}
	base, host := strings.ToLower(b.Hostname()), strings.ToLower(u.Hostname())
	// Without a base host every host ending in "." would count as a subdomain.
	if strings.TrimPrefix(base, "www.") == "" {
		return false
	}
	if host == base {
		return true
	}
	if p.MatchWWW && strings.TrimPrefix(base, "www.") == strings.TrimPrefix(host, "www.") {
		return true
	}
	return p.IncludeSubdomains && strings.HasSuffix(host, "."+strings.TrimPrefix(base, "www."))
}

// PHP on glibc 2.41 retries byte matching after any unsuccessful UTF-8 match.
func glob(pattern, value string) bool {
	if utf8.ValidString(pattern) && utf8.ValidString(value) && matchGlob(pattern, value, true) {
		return true
	}
	return matchGlob(pattern, value, false)
}

func matchGlob(pattern, value string, wide bool) bool {
	p, v, star, retry := 0, 0, -1, 0
	for v < len(value) {
		character, valueNext := globCharacter(value, v, wide)
		if p < len(pattern) {
			literal, next := globCharacter(pattern, p, wide)
			matched := false
			switch literal {
			case '*':
				star, retry, p = p+1, v, p+1
				continue
			case '?':
				matched = true
			case '\\':
				if next < len(pattern) {
					literal, next = globCharacter(pattern, next, wide)
					matched = literal == character
				}
			case '[':
				next, matched = matchBracket(pattern, p, character, wide)
			default:
				matched = literal == character
			}
			if matched {
				p, v = next, valueNext
				continue
			}
		}
		if star < 0 {
			return false
		}
		_, retry = globCharacter(value, retry, wide)
		p, v = star, retry
	}
	for p < len(pattern) && pattern[p] == '*' {
		p++
	}
	return p == len(pattern)
}

func globCharacter(value string, i int, wide bool) (rune, int) {
	if wide {
		r, size := utf8.DecodeRuneInString(value[i:])
		return r, i + size
	}
	return rune(value[i]), i + 1
}

func matchBracket(pattern string, start int, value rune, wide bool) (int, bool) {
	i := start + 1
	negated := i < len(pattern) && (pattern[i] == '!' || pattern[i] == '^')
	if negated {
		i++
	}
	first, matched, valid := i, false, true
	for i < len(pattern) {
		if pattern[i] == ']' && i > first {
			return i + 1, valid && matched != negated
		}
		if strings.HasPrefix(pattern[i:], "[:") {
			if end := strings.Index(pattern[i+2:], ":]"); end >= 0 {
				name := pattern[i+2 : i+2+end]
				if strings.IndexFunc(name, func(r rune) bool { return r < 'a' || r >= 'z' }) < 0 {
					ok, known := matchClass(name, value, wide)
					valid = valid && (known || matched)
					matched = matched || ok
					i += end + 4
					continue
				}
			}
		}
		if strings.HasPrefix(pattern[i:], "[=") && i+2 < len(pattern) {
			equivalent, next := globCharacter(pattern, i+2, wide)
			if strings.HasPrefix(pattern[next:], "=]") {
				matched = matched || value == equivalent
				i = next + 2
				continue
			}
		}
		collating := strings.HasPrefix(pattern[i:], "[.")
		lo, next, known := bracketCharacter(pattern, i, wide)
		if next > len(pattern) {
			break
		}
		i = next
		valid = valid && (known || matched)
		// PHP's libc drops the collating symbol before a trailing hyphen.
		if collating && strings.HasPrefix(pattern[i:], "-]") {
			continue
		}
		if i+1 < len(pattern) && pattern[i] == '-' && pattern[i+1] != ']' {
			if wide && value > 255 {
				// glibc skips only the first upper-bound character when collation lookup fails.
				_, i = globCharacter(pattern, i+1, wide)
				continue
			}
			hi, next, known := bracketCharacter(pattern, i+1, wide)
			if next > len(pattern) {
				break
			}
			i = next
			valid = valid && (known || matched)
			if wide && hi > 255 {
				// C.UTF-8 has no wide collation entries beyond Latin-1.
				hi = lo
			}
			matched = matched || (value <= 255 && lo <= value && value <= hi)
			continue
		}
		matched = matched || value == lo
	}
	return start + 1, value == '['
}

func bracketCharacter(pattern string, i int, wide bool) (rune, int, bool) {
	if pattern[i] == '\\' {
		if i+1 == len(pattern) {
			return 0, len(pattern) + 1, false
		}
		r, next := globCharacter(pattern, i+1, wide)
		return r, next, true
	}
	if strings.HasPrefix(pattern[i:], "[.") {
		if end := strings.Index(pattern[i+2:], ".]"); end >= 0 {
			r, next := globCharacter(pattern, i+2, wide)
			return r, i + end + 4, next == i+end+2
		}
	}
	r, next := globCharacter(pattern, i, wide)
	return r, next, true
}

func matchClass(name string, value rune, wide bool) (bool, bool) {
	alpha := value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z'
	digit := value >= '0' && value <= '9'
	lower, upper := value >= 'a' && value <= 'z', value >= 'A' && value <= 'Z'
	blank := value == ' ' || value == '\t'
	control := value < 32 || value == 127
	space := value == ' ' || value >= '\t' && value <= '\r'
	printable, graph := value >= 32 && value <= 126, value >= 33 && value <= 126
	if wide && value >= utf8.RuneSelf {
		alpha = unicode.IsLetter(value) || unicode.In(value, unicode.Nl, unicode.Other_Alphabetic, unicode.Nd)
		lower = unicode.IsLower(value) || unicode.Is(unicode.Other_Lowercase, value) || unicode.ToUpper(value) != value
		upper = unicode.IsUpper(value) || unicode.Is(unicode.Other_Uppercase, value) || unicode.ToLower(value) != value
		space = unicode.IsSpace(value) && value != 0x85 && value != 0xa0 && value != 0x2007 && value != 0x202f
		blank = space && unicode.Is(unicode.Zs, value)
		control = unicode.IsControl(value) || unicode.In(value, unicode.Zl, unicode.Zp)
		printable = unicode.In(value, unicode.L, unicode.M, unicode.N, unicode.P, unicode.S, unicode.Zs, unicode.Co, unicode.Cf)
		graph = printable && !space
	}
	switch name {
	case "alnum":
		return alpha || digit, true
	case "alpha":
		return alpha, true
	case "blank":
		return blank, true
	case "cntrl":
		return control, true
	case "digit":
		return digit, true
	case "graph":
		return graph, true
	case "lower":
		return lower, true
	case "print":
		return printable, true
	case "punct":
		return graph && !alpha && !digit, true
	case "space":
		return space, true
	case "upper":
		return upper, true
	case "xdigit":
		return digit || value >= 'a' && value <= 'f' || value >= 'A' && value <= 'F', true
	default:
		return false, false
	}
}

// scopeURL is the spelling of a URL that scope checks judge. Requests reach the
// same resource for an upper-case host, a default port, a decimal IPv4 host, a
// percent-encoded unreserved character or dot segments, so patterns, profiles
// and robots rules see the canonical form instead of the one a page wrote.
func scopeURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	if n, e := strconv.ParseUint(host, 10, 32); e == nil && strings.Trim(host, "0123456789") == "" {
		host = netip.AddrFrom4([4]byte{byte(n >> 24), byte(n >> 16), byte(n >> 8), byte(n)}).String()
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if port := u.Port(); port != "" && !(scheme == "https" && port == "443") && !(scheme == "http" && port == "80") {
		host += ":" + port
	}
	// Keep the original spelling: EscapedPath would also escape non-ASCII characters.
	path := u.RawPath
	if path == "" {
		path = u.EscapedPath()
	}
	path = removeDotSegments(normalizeEscapes(path))
	if path == "" {
		path = "/"
	}
	out := scheme + "://" + host + path
	if u.RawQuery != "" || u.ForceQuery {
		out += "?" + normalizeEscapes(u.RawQuery)
	}
	return out
}

// normalizeEscapes decodes percent-encoded unreserved characters and upper-cases other escapes.
func normalizeEscapes(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) {
			if n, err := strconv.ParseUint(s[i+1:i+3], 16, 8); err == nil {
				c := byte(n)
				if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '.' || c == '_' || c == '~' {
					b.WriteByte(c)
				} else {
					b.WriteString(strings.ToUpper(s[i : i+3]))
				}
				i += 2
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// removeDotSegments follows RFC 3986 section 5.2.4.
func removeDotSegments(in string) string {
	out := ""
	for in != "" {
		switch {
		case strings.HasPrefix(in, "../"):
			in = in[3:]
		case strings.HasPrefix(in, "./"):
			in = in[2:]
		case strings.HasPrefix(in, "/./"):
			in = in[2:]
		case in == "/.":
			in = "/"
		case strings.HasPrefix(in, "/../"), in == "/..":
			in = "/" + strings.TrimPrefix(strings.TrimPrefix(in, "/.."), "/")
			out = out[:max(0, strings.LastIndexByte(out, '/'))]
		case in == "." || in == "..":
			in = ""
		default:
			end := strings.IndexByte(in[1:], '/')
			if end < 0 {
				out, in = out+in, ""
			} else {
				out, in = out+in[:end+1], in[end+1:]
			}
		}
	}
	return out
}

// maxPatternURLLength is the longest URL PHP's fnmatch can match.
const maxPatternURLLength = 1024

func matches(patterns []string, u string) bool {
	if len(u) > maxPatternURLLength {
		return false
	}
	for _, p := range patterns {
		if glob(p, u) {
			return true
		}
	}
	return false
}
