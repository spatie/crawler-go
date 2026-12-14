package crawler_test

import (
	"strings"
	"testing"

	crawler "github.com/spatie/crawler-go"
)

func TestCrawlPatterns(t *testing.T) {
	for _, tc := range []struct {
		name, pattern, suffix string
		match                 bool
	}{
		{"star crosses slashes", "*/a*d", "a/b/c/d", true},
		{"question crosses slash", "*/a?b", "a/b", true},
		{"case sensitive", "*/UPPER", "upper", false},
		{"bracket list", "*/[abc]", "b", true},
		{"range", "*/[a-z][0-9]", "m5", true},
		{"negation", "*/[!a-c]", "z", true},
		{"negation rejects", "*/[!a-c]", "b", false},
		{"caret negation", "*/[^a-c]", "z", true},
		{"class crosses slash", "*/a[/]b", "a/b", true},
		{"named class", "*/[[:digit:]][[:upper:]]", "5A", true},
		{"named class rejects", "*/[[:digit:]]", "a", false},
		{"unknown class", "*/[[:bogus:]]", "b", false},
		{"matched before unknown class", "*/[a[:bogus:]]", "a", true},
		{"collating symbol", "*/[[.a.]]", "a", true},
		{"equivalence class", "*/[[=a=]]", "a", true},
		{"collating range", "*/[[.a.]-[.z.]]", "m", true},
		{"collating trailing hyphen", "*/[[.a.]-]", "-", true},
		{"collating trailing hyphen excludes symbol", "*/[[.a.]-]", "a", false},
		{"literal closing bracket", "*/[]a]", "]", true},
		{"literal hyphen", "*/[-a]", "-", true},
		{"trailing hyphen", "*/[a-]", "-", true},
		{"reversed range", "*/[z-a]", "z", false},
		{"escaped star", `*/\*`, "*", true},
		{"escaped star rejects", `*/\*`, "other", false},
		{"escaped question", `*/\?`, "?", true},
		{"escaped bracket", `*/\[x]`, "[x]", true},
		{"escaped range delimiter", `*/[a\-c]`, "-", true},
		{"escaped closing bracket", `*/[a\]]`, "]", true},
		{"trailing escape", "*/a\\", "a\\", false},
		{"unclosed bracket", "*/[abc", "[abc", true},
		{"empty bracket", "*/[]", "[]", true},
		{"empty negated bracket", "*/[!]", "[!]", true},
		{"byte fallback wildcard", "*/??", "é", true},
		{"character wildcard", "*/?", "é", true},
		{"wildcard rejects extra character and byte", "*/???", "é", false},
		{"four byte character wildcard", "*/?", "😀", true},
		{"four byte fallback wildcard", "*/????", "😀", true},
		{"neither character nor byte length", "*/??", "😀", false},
		{"mixed character lengths", "*/??", "é中", true},
		{"combining sequence is two characters", "*/??", "e\u0301", true},
		{"combining sequence is not one character", "*/?", "e\u0301", false},
		{"star retries on character boundary", "*?é", "中é", true},
		{"star followed by unicode and wildcard", "*é?", "中é😀", true},
		{"literal unicode", "*/é", "é", true},
		{"literal unicode rejects shared prefix", "*/é", "ê", false},
		{"unicode is not normalized", "*/é", "e\u0301", false},
		{"unicode bracket", "*/[é]", "é", true},
		{"unicode bracket rejects shared byte", "*/[é]", "ê", false},
		{"unicode bracket accepts second character", "*/[é中]", "中", true},
		{"unicode bracket rejects other character", "*/[é中]", "文", false},
		{"unicode negation accepts other character", "*/[!é]", "ê", true},
		{"unicode negation rejects character", "*/[!é]", "é", false},
		{"unicode caret negation", "*/[^中]", "文", true},
		{"unicode caret negation rejects", "*/[^中]", "中", false},
		{"latin1 unicode range", "*/[é-ë]", "ê", true},
		{"latin1 unicode range excludes", "*/[é-ë]", "è", false},
		{"unknown collation range", "*/[α-ω]", "β", false},
		{"unknown collation equal endpoints", "*/[Ā-Ā]", "Ā", false},
		{"unknown upper collation matches lower", "*/[é-ω]", "é", true},
		{"unknown upper collation excludes middle", "*/[é-ω]", "ê", false},
		{"unknown collation escaped upper bound", `*/[!a-\]]`, "α", false},
		{"unknown collation escaped bound leaves suffix", `*/[!a-\]]`, "α]", true},
		{"unknown collation symbol upper bound", "*/[!a-[.a.]]", "α", false},
		{"unknown collation symbol bound leaves suffix", "*/[!a-[.a.]]", "α]", true},
		{"escaped unicode", `*/\é`, "é", true},
		{"escaped unicode rejects shared prefix", `*/\é`, "ê", false},
		{"escaped unicode bracket", `*/[\é]`, "é", true},
		{"unicode collating symbol", "*/[[.中.]]", "中", true},
		{"unicode equivalence class", "*/[[=中=]]", "中", true},
		{"unicode collating range", "*/[[.é.]-[.ë.]]", "ê", true},
		{"unicode unclosed bracket", "*/[é", "[é", true},
		{"unicode matched before unknown class", "*/[é[:bogus:]]", "é", true},
		{"malformed unicode class is a bracket list", "*/[[:α:]]", "α]", true},
		{"malformed unicode class includes literal bracket", "*/[[:α:]]", "[]", true},
		{"uppercase class name is a bracket list", "*/[[:Alpha:]]", "[]", true},
		{"class name containing z is a bracket list", "*/[[:zz:]]", "[]", true},
		{"long malformed class name is a bracket list", "*/[[:abcdefghijklmnopqrstuvwxyz:]]", "[]", true},
		{"invalid utf8 pattern uses bytes", "*/[\xc3]?", "é", true},
		{"invalid utf8 value is not replacement character", "*/�", "\xff", false},
		{"unicode alpha", "*/[[:alpha:]]", "é", true},
		{"unicode alpha cjk", "*/[[:alpha:]]", "中", true},
		{"unicode alpha includes nonascii digits", "*/[[:alpha:]]", "١", true},
		{"unicode alpha includes alphabetic marks", "*/[[:alpha:]]", "\u05b0", true},
		{"unicode alpha excludes other marks", "*/[[:alpha:]]", "\u0301", false},
		{"unicode alpha excludes ascii digits", "*/[[:alpha:]]", "5", false},
		{"unicode alpha negation", "*/[![:alpha:]]", "é", false},
		{"unicode alpha negation accepts symbol", "*/[![:alpha:]]", "😀", true},
		{"unicode alnum", "*/[[:alnum:]]", "١", true},
		{"unicode lower", "*/[[:lower:]]", "é", true},
		{"unicode lower rejects upper", "*/[[:lower:]]", "É", false},
		{"unicode upper", "*/[[:upper:]]", "É", true},
		{"unicode upper rejects lower", "*/[[:upper:]]", "é", false},
		{"unicode lower includes lowercase property", "*/[[:lower:]]", "ⅳ", true},
		{"unicode upper includes uppercase property", "*/[[:upper:]]", "Ⅳ", true},
		{"unicode titlecase is lower", "*/[[:lower:]]", "ǅ", true},
		{"unicode titlecase is upper", "*/[[:upper:]]", "ǅ", true},
		{"unicode greek titlecase is upper", "*/[[:upper:]]", "ᾈ", true},
		{"unicode digit remains ascii", "*/[[:digit:]]", "١", false},
		{"unicode xdigit remains ascii", "*/[[:xdigit:]]", "Ｆ", false},
		{"unicode print", "*/[[:print:]]", "😀", true},
		{"unicode print includes private use", "*/[[:print:]]", "\ue000", true},
		{"unicode print excludes unassigned", "*/[[:print:]]", "\u0378", false},
		{"unicode graph includes format", "*/[[:graph:]]", "\u200b", true},
		{"unicode graph excludes breaking space", "*/[[:graph:]]", "\u2003", false},
		{"unicode blank", "*/[[:blank:]]", "\u2003", true},
		{"unicode blank excludes nbsp", "*/[[:blank:]]", "\u00a0", false},
		{"unicode space", "*/[[:space:]]", "\u2003", true},
		{"unicode space excludes nbsp", "*/[[:space:]]", "\u00a0", false},
		{"unicode space excludes figure space", "*/[[:space:]]", "\u2007", false},
		{"unicode space excludes narrow nbsp", "*/[[:space:]]", "\u202f", false},
		{"unicode space excludes next line", "*/[[:space:]]", "\u0085", false},
		{"unicode control includes separators", "*/[[:cntrl:]]", "\u2028", true},
		{"unicode control includes next line", "*/[[:cntrl:]]", "\u0085", true},
		{"unicode punct includes symbols", "*/[[:punct:]]", "😀", true},
		{"unicode punct includes nbsp", "*/[[:punct:]]", "\u00a0", true},
		{"unicode punct includes nonalphabetic numbers", "*/[[:punct:]]", "²", true},
		{"unicode punct excludes letters", "*/[[:punct:]]", "é", false},
		{"1024 bytes", "*", strings.Repeat("x", 1024-len("https://example.com/")), true},
		{"1025 bytes", "*", strings.Repeat("x", 1025-len("https://example.com/")), false},
		{"1024 multibyte bytes", "*", strings.Repeat("é", (1024-len("https://example.com/"))/2), true},
		{"1025 multibyte bytes", "*", "x" + strings.Repeat("é", (1025-len("https://example.com/")-1)/2), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, always := range []bool{true, false} {
				name := "never"
				if always {
					name = "always"
				}
				t.Run(name, func(t *testing.T) {
					const seed = "https://seed.example.com/"
					target := "https://example.com/" + tc.suffix
					var admitted bool
					c := newCrawler(t, seed, func(c *crawler.Config) {
						c.IgnoreRobots = true
						c.Concurrency = 1
						c.Profile = crawler.ProfileFunc(func(u string) bool { return u == seed || !always })
						c.AlwaysCrawl = []string{seed}
						if always {
							c.AlwaysCrawl = append(c.AlwaysCrawl, tc.pattern)
							c.NeverCrawl = []string{tc.pattern}
						} else {
							c.NeverCrawl = []string{tc.pattern}
						}
						c.Client.Transport = crawler.FakeTransport{seed: {Body: "seed"}}
						c.Parser = crawler.ParserFunc(func(_ []byte, u string) ([]crawler.ExtractedURL, error) {
							if u == seed {
								return []crawler.ExtractedURL{{URL: target}}, nil
							}
							return nil, nil
						})
						c.Observers = []crawler.Observer{crawler.Callbacks{OnCrawled: func(r *crawler.Response, _ crawler.Progress) {
							if r.URL == target {
								admitted = true
							}
						}, OnFailed: func(f crawler.Failure, _ crawler.Progress) {
							if f.URL == target {
								admitted = true
							}
						}}}
					})
					if _, err := c.Start(t.Context()); err != nil {
						t.Fatal(err)
					}
					want := tc.match
					if !always {
						// A URL too long to match cannot be shown to fall outside NeverCrawl.
						want = !tc.match && len(target) <= 1024
					}
					if admitted != want {
						t.Fatalf("pattern %q, URL %q: admitted = %t, want %t", tc.pattern, target, admitted, want)
					}
				})
			}
		})
	}
}

func TestAlwaysCrawlOverridesProfileNeverAndRobots(t *testing.T) {
	const seed = "https://example.com/"
	const target = seed + "b*"
	var crawled []string
	c := newCrawler(t, seed, func(c *crawler.Config) {
		c.Concurrency = 1
		c.Profile = crawler.ProfileFunc(func(string) bool { return false })
		c.AlwaysCrawl = []string{seed, `*/[a-c]\*`}
		c.NeverCrawl = []string{"*"}
		c.Client.Transport = crawler.FakeTransport{
			seed:                {Body: `<a href="/b*">Forced</a>`},
			target:              {Body: "target"},
			seed + "robots.txt": {Body: "User-agent: *\nDisallow: /"},
		}
		c.Observers = []crawler.Observer{crawler.Callbacks{OnCrawled: func(r *crawler.Response, _ crawler.Progress) {
			crawled = append(crawled, r.URL)
		}}}
	})
	if _, err := c.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(crawled) != 2 {
		t.Fatalf("crawled = %v, want seed and forced URL", crawled)
	}
	if crawled[1] != target {
		t.Fatalf("crawled = %v, want forced URL %q", crawled, target)
	}
}
