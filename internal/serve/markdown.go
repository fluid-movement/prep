package serve

import (
	"bytes"
	"fmt"
	"html/template"
	"net/url"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/okf"
)

// links says where a markdown text lives, so its links resolve to pages.
type links struct {
	// base is the project's page, ending in a slash.
	base string
	// from is the bundle path the text is written in ("/" for issue text).
	from string
}

// markdown renders record and issue text as HTML: GitHub-flavoured markdown
// (tables, task lists, strikethrough, bare URLs). Raw HTML is shown as
// escaped text, and images show their alt text rather than loading. Links go
// through links.resolve. The output is safe to print unescaped: every node a
// record can carry markup in is written here.
func markdown(src string, l links) template.HTML {
	pc := parser.NewContext()
	pc.Set(linksKey, l)
	var b bytes.Buffer
	if err := mdEngine.Convert([]byte(src), &b, parser.WithContext(pc)); err != nil {
		return template.HTML(template.HTMLEscapeString(src))
	}
	return template.HTML(b.String())
}

// mdEngine is the one goldmark instance: it holds no per-text state. The
// links of a text travel in the parse context; resolveLinks (an AST
// transformer) resolves every destination and leaves the result on the node,
// which the renderer reads. BenchmarkMarkdown: one shared instance renders a
// short text in about half the time and a fifth of the allocations of an
// instance built per call.
var mdEngine = goldmark.New(
	goldmark.WithExtensions(
		extension.Strikethrough,
		extension.Linkify,
		extension.TaskList,
		// Alignment as an align attribute, not an inline style.
		extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)),
	),
	goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(resolveLinks{}, 100))),
	// goldmark's HTML renderer is at priority 1000 and a lower value
	// registers later, so this one replaces its functions.
	goldmark.WithRendererOptions(renderer.WithNodeRenderers(
		util.Prioritized(&mdRenderer{}, 0),
	)),
)

var linksKey = parser.NewContextKey()

// The attributes resolveLinks leaves on a link node: the resolved href
// (absent when the link is not a link) and "ext" for an external one.
const (
	attrHref = "prep-href"
	attrExt  = "prep-ext"
)

// resolveLinks resolves the destination of every link and autolink with the
// links of the text being parsed.
type resolveLinks struct{}

func (resolveLinks) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	l, _ := pc.Get(linksKey).(links)
	src := reader.Source()
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		var dest string
		switch n := n.(type) {
		case *ast.Link:
			dest = string(n.Destination)
		case *ast.AutoLink:
			dest = string(n.URL(src))
		default:
			return ast.WalkContinue, nil
		}
		if href, ext, ok := l.resolve(dest); ok {
			n.SetAttributeString(attrHref, href)
			n.SetAttributeString(attrExt, ext)
		}
		return ast.WalkContinue, nil
	})
}

// resolved is the href resolveLinks left on a node.
func resolved(n ast.Node) (href string, ext, ok bool) {
	v, ok := n.AttributeString(attrHref)
	if !ok {
		return "", false, false
	}
	e, _ := n.AttributeString(attrExt)
	href, _ = v.(string)
	ext, _ = e.(bool)
	return href, ext, true
}

// mdRenderer overrides the HTML renderer for the nodes that carry links or
// raw markup. Everything else renders as goldmark's default.
type mdRenderer struct{}

func (r *mdRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindHeading, r.heading)
	reg.Register(ast.KindLink, r.link)
	reg.Register(ast.KindAutoLink, r.autoLink)
	reg.Register(ast.KindImage, r.image)
	reg.Register(ast.KindRawHTML, r.rawHTML)
	reg.Register(ast.KindHTMLBlock, r.htmlBlock)
}

// heading renders a heading one level lower than written (at most h6): the
// page's title is the h1, so text from a record never adds another.
func (r *mdRenderer) heading(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	level := min(n.(*ast.Heading).Level+1, 6)
	if entering {
		_, _ = fmt.Fprintf(w, "<h%d>", level)
	} else {
		_, _ = fmt.Fprintf(w, "</h%d>\n", level)
	}
	return ast.WalkContinue, nil
}

func (r *mdRenderer) link(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	ln := n.(*ast.Link)
	href, ext, ok := resolved(ln)
	if !ok {
		// Plain text: the children still render, without the anchor.
		return ast.WalkContinue, nil
	}
	if entering {
		writeAnchor(w, href, ext)
	} else {
		_, _ = w.WriteString("</a>")
	}
	return ast.WalkContinue, nil
}

func (r *mdRenderer) autoLink(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	an := n.(*ast.AutoLink)
	label := util.EscapeHTML(an.Label(src))
	href, ext, ok := resolved(an)
	if !ok {
		_, _ = w.Write(label)
		return ast.WalkContinue, nil
	}
	writeAnchor(w, href, ext)
	_, _ = w.Write(label)
	_, _ = w.WriteString("</a>")
	return ast.WalkContinue, nil
}

// image writes nothing for the image itself, so its alt text shows as text.
func (r *mdRenderer) image(_ util.BufWriter, _ []byte, _ ast.Node, _ bool) (ast.WalkStatus, error) {
	return ast.WalkContinue, nil
}

func (r *mdRenderer) rawHTML(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	seg := n.(*ast.RawHTML).Segments
	for i := 0; i < seg.Len(); i++ {
		sg := seg.At(i)
		_, _ = w.Write(util.EscapeHTML(sg.Value(src)))
	}
	return ast.WalkSkipChildren, nil
}

func (r *mdRenderer) htmlBlock(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	hb := n.(*ast.HTMLBlock)
	if entering {
		lines := hb.Lines()
		for i := 0; i < lines.Len(); i++ {
			ln := lines.At(i)
			_, _ = w.Write(util.EscapeHTML(ln.Value(src)))
		}
	} else if hb.HasClosure() {
		_, _ = w.Write(util.EscapeHTML(hb.ClosureLine.Value(src)))
	}
	return ast.WalkContinue, nil
}

func writeAnchor(w util.BufWriter, href string, ext bool) {
	_, _ = w.WriteString(`<a href="`)
	_, _ = w.Write(util.EscapeHTML([]byte(href)))
	_, _ = w.WriteString(`"`)
	if ext {
		_, _ = w.WriteString(` target="_blank" rel="noopener"`)
	}
	_, _ = w.WriteString(`>`)
}

// resolve maps a link destination to where it goes. http and https links
// stay external (ext is true). A bare issue ID goes to the issue's page. A
// link to a markdown file is a bundle link, resolved as okf resolves them,
// and goes to the entry's page. Anything else is not a link: ok is false and
// the text shows plain.
func (l links) resolve(dest string) (href string, ext, ok bool) {
	u, err := url.Parse(dest)
	if err != nil {
		return "", false, false
	}
	if u.Scheme != "" {
		if (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" {
			return u.String(), true, true
		}
		return "", false, false
	}
	if u.Host != "" {
		return "", false, false // a scheme-relative URL, //host/...
	}
	p := u.Path
	if id, inIssues := l.issueRef(p); inIssues {
		if id == "" {
			return "", false, false // under issues/ but not an issue ID
		}
		return l.base + "i/" + url.PathEscape(id), false, true
	}
	switch {
	case domain.ValidID(p):
		return l.base + "i/" + url.PathEscape(p), false, true
	case strings.HasSuffix(p, ".md"):
		return entryHref(l.base, okf.ResolveLink(l.from, p)), false, true
	}
	return "", false, false
}

// issueRef says whether a link path is in the issues folder: the repository
// form .prep/issues/<id>/..., or a bundle path /issues/<id>/... (a relative
// path is resolved from the text as okf resolves it). It returns the issue ID
// when the path names one, and "" when it is under issues/ without a valid ID.
func (l links) issueRef(p string) (id string, inIssues bool) {
	bp := okf.ResolveLink(l.from, p)
	if rest, ok := strings.CutPrefix(p, ".prep/"); ok {
		bp = "/" + rest
	}
	rest, ok := strings.CutPrefix(bp, "/issues/")
	if !ok {
		return "", false
	}
	seg, _, _ := strings.Cut(rest, "/")
	if domain.ValidID(seg) {
		return seg, true
	}
	return "", true
}
