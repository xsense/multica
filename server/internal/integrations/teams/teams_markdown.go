package teams

import (
	"net/url"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Agent text is Multica markdown: @mentions are links to mention://, file
// references are long SharePoint URLs. Teams renders neither well, so
// teamsMarkdown rewrites those pieces and leaves the rest of the markdown
// (bold, lists, quotes, code) for Teams to render.

// teamsInlineRe matches, in order of preference: a Multica mention, a
// markdown link or image, a bare URL.
var teamsInlineRe = regexp.MustCompile(
	`\[@?([^\]\n]+?)\]\(mention://(member|agent|squad|issue|all)/([0-9a-fA-F-]+|all)\)` +
		`|!?\[([^\]\n]*)\]\(<?([^)\s>]+)>?(?:\s+"[^"\n]*")?\)` +
		`|(https?://[^\s<>()\[\]]+)`)

// bareURLRewriteMin is the length from which a bare URL is replaced by a
// short label; shorter ones read fine and Teams links them itself.
const bareURLRewriteMin = 60

// teamsMarkdown makes agent-written markdown readable in Teams. appURL and
// slug turn issue mentions into links; empty leaves them as bold text.
func teamsMarkdown(src, appURL, slug string) string {
	appHost := ""
	if u, err := url.Parse(appURL); err == nil {
		appHost = strings.ToLower(u.Hostname())
	}
	var out strings.Builder
	inFence := false
	for i, line := range strings.Split(src, "\n") {
		if i > 0 {
			out.WriteByte('\n')
		}
		if isFenceLine(line) {
			inFence = !inFence
			out.WriteString(line)
			continue
		}
		if inFence {
			out.WriteString(line)
			continue
		}
		// Odd backtick-separated parts are inline code: left as written.
		parts := strings.Split(line, "`")
		for j, part := range parts {
			if j > 0 {
				out.WriteByte('`')
			}
			if j%2 == 1 && j < len(parts)-1 {
				out.WriteString(part)
				continue
			}
			out.WriteString(rewriteInline(part, appURL, slug, appHost))
		}
	}
	return out.String()
}

func isFenceLine(line string) bool {
	t := strings.TrimLeft(line, " >")
	return strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")
}

func rewriteInline(s, appURL, slug, appHost string) string {
	var out strings.Builder
	last := 0
	for _, m := range teamsInlineRe.FindAllStringSubmatchIndex(s, -1) {
		out.WriteString(escapeHTMLText(s[last:m[0]]))
		last = m[1]
		group := func(n int) string {
			if m[2*n] < 0 {
				return ""
			}
			return s[m[2*n]:m[2*n+1]]
		}
		switch {
		case m[2] >= 0: // mention
			out.WriteString(renderMention(group(1), group(2), group(3), appURL, slug))
		case m[10] >= 0: // markdown link or image
			out.WriteString(renderLink(group(4), group(5), appHost))
		default: // bare URL
			raw, tail := trimURLPunct(group(6))
			if len(raw) >= bareURLRewriteMin || isSharePointHost(hostOf(raw)) {
				out.WriteString(renderLink("", raw, appHost))
			} else {
				out.WriteString(raw)
			}
			out.WriteString(tail)
		}
	}
	out.WriteString(escapeHTMLText(s[last:]))
	return out.String()
}

func renderMention(label, kind, id, appURL, slug string) string {
	label = strings.TrimPrefix(strings.TrimSpace(label), "@")
	switch kind {
	case "issue":
		if appURL != "" && slug != "" {
			return "[" + escapeLinkLabel(label) + "](" + appURL + "/" + url.PathEscape(slug) + "/issues/" + url.PathEscape(id) + ")"
		}
		return "**" + escapeMarkdown(label) + "**"
	case "all":
		return "**@all**"
	}
	return "**@" + escapeMarkdown(label) + "**"
}

// renderLink writes a link with a readable label. A link to a host other
// than Multica or SharePoint shows its host beside the label, so the text an
// agent chose cannot pass the link off as somewhere else.
func renderLink(label, raw, appHost string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "mailto") {
		return escapeMarkdown(label)
	}
	host := strings.ToLower(u.Hostname())
	label = strings.TrimSpace(label)
	if label == "" || looksLikeURL(label) {
		label = friendlyLinkName(u)
	}
	target := strings.NewReplacer(" ", "%20", "(", "%28", ")", "%29").Replace(u.String())
	link := "[" + escapeLinkLabel(label) + "](" + target + ")"
	if u.Scheme == "mailto" || host == appHost || isSharePointHost(host) {
		return link
	}
	return link + " (" + host + ")"
}

// friendlyLinkName names a link by the file it opens: SharePoint viewer
// links carry it in ?file=, other links in the last path segment.
func friendlyLinkName(u *url.URL) string {
	if f := strings.TrimSpace(u.Query().Get("file")); f != "" {
		return "📄 " + f
	}
	if base := path.Base(u.Path); base != "." && base != "/" {
		if name, err := url.PathUnescape(base); err == nil && strings.Contains(name, ".") && !strings.HasSuffix(strings.ToLower(name), ".aspx") {
			return "📄 " + name
		}
	}
	if u.Host != "" {
		return u.Hostname()
	}
	return u.String()
}

func looksLikeURL(s string) bool {
	l := strings.ToLower(s)
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://") || strings.HasPrefix(l, "www.")
}

func isSharePointHost(host string) bool {
	return host == "sharepoint.com" || strings.HasSuffix(host, ".sharepoint.com")
}

func hostOf(raw string) string {
	if u, err := url.Parse(raw); err == nil {
		return strings.ToLower(u.Hostname())
	}
	return ""
}

// trimURLPunct splits sentence punctuation off the end of a bare URL.
func trimURLPunct(raw string) (string, string) {
	t := strings.TrimRight(raw, ".,;:!?'\"")
	return t, raw[len(t):]
}

func escapeLinkLabel(s string) string {
	return strings.NewReplacer(`\`, `\\`, "[", `\[`, "]", `\]`).Replace(s)
}

// escapeHTMLText keeps "<tag>" in agent text visible instead of dropped.
func escapeHTMLText(s string) string {
	return strings.ReplaceAll(s, "<", "&lt;")
}

// truncateMarkdown shortens text to about limit runes on a line boundary,
// closing a code fence the cut left open.
func truncateMarkdown(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	cut := string([]rune(s)[:limit])
	if i := strings.LastIndexByte(cut, '\n'); i > len(cut)/2 {
		cut = cut[:i]
	}
	fences := 0
	for _, line := range strings.Split(cut, "\n") {
		if isFenceLine(line) {
			fences++
		}
	}
	cut = strings.TrimRight(cut, " \n")
	if fences%2 == 1 {
		cut += "\n```"
	}
	return cut + "\n…"
}
