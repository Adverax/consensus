package docs

// The check of the link from README.md to the design doc (task readme-link,
// A-03). It reads README.md and line 1 of docs/cft-vs-bft.md. It uses the Go
// standard library, no network and no child process.

import (
	"regexp"
	"strings"
	"testing"
)

const designDocPath = "docs/cft-vs-bft.md"

var rlLinkRe = regexp.MustCompile(`\[([^\]]*)\]\(([^)\s]*)\)`)

// rlMaskLine replaces with spaces each part of a line that cannot hold a design
// link: inline code spans and HTML comments (inComment carries the state of a
// comment that spans lines). It keeps the length of the line.
func rlMaskLine(s string, inComment bool) (string, bool) {
	b := []byte(s)
	for i := 0; i < len(b); {
		switch {
		case inComment:
			end := strings.Index(string(b[i:]), "-->")
			if end < 0 {
				blank(b[i:])
				return string(b), true
			}
			blank(b[i : i+end+3])
			i += end + 3
			inComment = false
		case strings.HasPrefix(string(b[i:]), "<!--"):
			inComment = true
		case b[i] == '`':
			end := strings.IndexByte(string(b[i+1:]), '`')
			if end < 0 {
				i++
				continue
			}
			blank(b[i : i+end+2])
			i += end + 2
		default:
			i++
		}
	}
	return string(b), inComment
}

func blank(b []byte) {
	for i := range b {
		b[i] = ' '
	}
}

func TestReadme_DesignDocLink(t *testing.T) {
	first, _, _ := strings.Cut(rdRead(t, designDocPath), "\n")
	title, ok := strings.CutPrefix(strings.TrimSpace(first), "# ")
	title = strings.TrimSpace(title)
	if !ok || title == "" {
		t.Fatalf("%s: line 1 is not a title that starts with \"# \"", designDocPath)
	}

	sec := loadReadme(t).section(t, "Architecture")
	var texts []string
	inComment := false
	for _, l := range sec.lines {
		if l.fence || l.fenced {
			continue
		}
		var masked string
		masked, inComment = rlMaskLine(l.text, inComment)
		for _, m := range rlLinkRe.FindAllStringSubmatchIndex(masked, -1) {
			if m[0] > 0 && masked[m[0]-1] == '\\' {
				continue
			}
			if masked[m[4]:m[5]] == designDocPath {
				texts = append(texts, masked[m[2]:m[3]])
			}
		}
	}

	if len(texts) == 0 {
		t.Fatalf("README section \"Architecture\": no design link, that is an inline link [text](%s) on one line", designDocPath)
	}
	for _, text := range texts {
		if text == title {
			return
		}
	}
	t.Errorf("README section \"Architecture\": the text of the link to %s is %q, want the title %q (line 1 of the file)", designDocPath, texts, title)
}
