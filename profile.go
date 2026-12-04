package crawler

import (
	"net/url"
	"strings"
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
	if host == base {
		return true
	}
	if p.MatchWWW && strings.TrimPrefix(base, "www.") == strings.TrimPrefix(host, "www.") {
		return true
	}
	return p.IncludeSubdomains && strings.HasSuffix(host, "."+strings.TrimPrefix(base, "www."))
}

// glob follows POSIX fnmatch in the C locale, without FNM_PATHNAME.
func glob(pattern, value string) bool {
	p, v, star, retry := 0, 0, -1, 0
	for v < len(value) {
		if p < len(pattern) {
			next, matched := p+1, false
			switch pattern[p] {
			case '*':
				star, retry, p = p+1, v, p+1
				continue
			case '?':
				matched = true
			case '\\':
				if next < len(pattern) {
					matched = pattern[next] == value[v]
					next++
				}
			case '[':
				next, matched = matchBracket(pattern, p, value[v])
			default:
				matched = pattern[p] == value[v]
			}
			if matched {
				p, v = next, v+1
				continue
			}
		}
		if star < 0 {
			return false
		}
		retry++
		p, v = star, retry
	}
	for p < len(pattern) && pattern[p] == '*' {
		p++
	}
	return p == len(pattern)
}

func matchBracket(pattern string, start int, value byte) (int, bool) {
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
				ok, known := matchClass(pattern[i+2:i+2+end], value)
				valid = valid && (known || matched)
				matched = matched || ok
				i += end + 4
				continue
			}
		}
		if strings.HasPrefix(pattern[i:], "[=") && i+4 < len(pattern) && pattern[i+3:i+5] == "=]" {
			matched = matched || value == pattern[i+2]
			i += 5
			continue
		}
		collating := strings.HasPrefix(pattern[i:], "[.")
		lo, next, known := bracketByte(pattern, i)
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
			hi, next, known := bracketByte(pattern, i+1)
			if next > len(pattern) {
				break
			}
			i = next
			valid = valid && (known || matched)
			matched = matched || (lo <= value && value <= hi)
			continue
		}
		matched = matched || value == lo
	}
	return start + 1, value == '['
}

func bracketByte(pattern string, i int) (byte, int, bool) {
	if pattern[i] == '\\' {
		if i+1 == len(pattern) {
			return 0, len(pattern) + 1, false
		}
		return pattern[i+1], i + 2, true
	}
	if strings.HasPrefix(pattern[i:], "[.") {
		if end := strings.Index(pattern[i+2:], ".]"); end >= 0 {
			return pattern[i+2], i + end + 4, end == 1
		}
	}
	return pattern[i], i + 1, true
}

func matchClass(name string, value byte) (bool, bool) {
	alpha := value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z'
	digit := value >= '0' && value <= '9'
	switch name {
	case "alnum":
		return alpha || digit, true
	case "alpha":
		return alpha, true
	case "blank":
		return value == ' ' || value == '\t', true
	case "cntrl":
		return value < 32 || value == 127, true
	case "digit":
		return digit, true
	case "graph":
		return value >= 33 && value <= 126, true
	case "lower":
		return value >= 'a' && value <= 'z', true
	case "print":
		return value >= 32 && value <= 126, true
	case "punct":
		return value >= 33 && value <= 126 && !alpha && !digit, true
	case "space":
		return value == ' ' || value >= '\t' && value <= '\r', true
	case "upper":
		return value >= 'A' && value <= 'Z', true
	case "xdigit":
		return digit || value >= 'a' && value <= 'f' || value >= 'A' && value <= 'F', true
	default:
		return false, false
	}
}

func matches(patterns []string, u string) bool {
	if len(u) > 1024 {
		return false
	}
	for _, p := range patterns {
		if glob(p, u) {
			return true
		}
	}
	return false
}
