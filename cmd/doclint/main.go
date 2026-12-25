// Command doclint checks OKF v0.3 document metadata and grep-friendly cross references.
package main

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

const okfVersion = "0.3"

// Size limits keep the AGENTS.md chain and each doc readable in one agent context load.
const (
	kib               = 1024
	agentsChainLimit  = 24 * kib
	rootAgentsLimit   = 10 * kib
	subdirAgentsLimit = 8 * kib
	docsDocumentLimit = 32 * kib
)

// Generated output and this command's own fixtures contain reference-shaped text on purpose.
var skipReferenceScan = []string{
	"prototype/index.html",
	"web/pnpm-lock.yaml",
	"cmd/doclint/main_test.go",
}

var (
	conceptKeyOrder = []string{"type", "title", "description", "tags", "status"}
	rootIndexKeys   = []string{"okf_version", "title", "description", "license"}
	statusValues    = []string{"draft", "stable", "deprecated"}

	typeByPathPrefix = []struct{ prefix, typ string }{
		{"docs/architecture/", "Architecture"},
		{"docs/plans/", "Plan"},
		{"docs/runbook/", "Runbook"},
		{"docs/work/active/", "Work Note"},
	}

	refExt = `(?:md|ts|js|svelte|go|py|sh|css|html|ya?ml|toml|jsonc?)`

	anchorDefRe  = regexp.MustCompile(`<a id="([^"]*)"></a>`)
	anchorIDRe   = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	mdLinkRe     = regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)\)`)
	pathAnchorRe = regexp.MustCompile(`((?:[\w.-]+/)*[\w.-]+\.` + refExt + `)#([A-Za-z_][\w-]*)`)
	indexEntryRe = regexp.MustCompile(`^\* \[[^\]]+\]\(([^)\s]+)\)`)
	urlSchemeRe  = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
	// Heading-quote references often wrap, so this pattern runs over the whole file.
	codeSpanRe     = regexp.MustCompile("`[^`]*`")
	lineAnchorRe   = regexp.MustCompile(`^L\d+$`)
	headingQuoteRe = regexp.MustCompile("`[^`\\n]+\\.md`,\\s*\"")

	forbiddenRefs = []struct {
		re  *regexp.Regexp
		msg string
	}{
		{regexp.MustCompile(`[\w./-]+\.` + refExt + `(?::\d+\b|#L\d+)`), "줄 번호 참조 대신 `path#anchor`를 쓴다"},
		{regexp.MustCompile(`(?i)\b(?:sections?|lines?)\s+\d`), "section/line 번호 참조 대신 `path#anchor`를 쓴다"},
		{regexp.MustCompile(`§\s*\d|섹션\s*\d|(?:^|[^\w.])\d+(?:\.\d+)*\s*(?:절|섹션)|(?:^|[^\w.])\d+\.\d+의|\d+\s*번째\s*줄`), "절 번호 참조 대신 `path#anchor`를 쓴다"},
		{regexp.MustCompile(`\bM\d-\d+\b`), "마일스톤 항목은 docs/plans/letterway/milestones.md의 mN anchor로 링크한다"},
	}
)

type problem struct {
	path string
	line int
	msg  string
}

func (p problem) String() string {
	if p.line == 0 {
		return fmt.Sprintf("%s: %s", p.path, p.msg)
	}
	return fmt.Sprintf("%s:%d: %s", p.path, p.line, p.msg)
}

type checker struct {
	repo     fs.FS
	files    []string
	problems []problem
}

func main() {
	out, err := exec.CommandContext(context.Background(), "git", "ls-files", "-z").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "doclint: git ls-files:", err)
		os.Exit(2)
	}
	files := strings.Split(strings.TrimRight(string(out), "\x00"), "\x00")
	problems := lint(os.DirFS("."), files)
	for _, p := range problems {
		fmt.Println(p)
	}
	if len(problems) > 0 {
		fmt.Fprintf(os.Stderr, "doclint: %d problem(s)\n", len(problems))
		os.Exit(1)
	}
}

func lint(repo fs.FS, files []string) []problem {
	c := &checker{repo: repo}
	for _, f := range files {
		if _, err := fs.Stat(repo, f); err == nil {
			c.files = append(c.files, f)
		}
	}
	for _, f := range c.files {
		if strings.HasSuffix(f, ".md") {
			c.checkOKF(f)
			c.checkSize(f)
		}
		if !slices.Contains(skipReferenceScan, f) {
			c.checkReferences(f)
		}
	}
	return c.problems
}

func (c *checker) report(file string, line int, format string, args ...any) {
	c.problems = append(c.problems, problem{file, line, fmt.Sprintf(format, args...)})
}

func (c *checker) read(file string) string {
	data, err := fs.ReadFile(c.repo, file)
	if err != nil {
		c.report(file, 0, "읽기 실패: %v", err)
		return ""
	}
	return string(data)
}

func (c *checker) checkOKF(file string) {
	body := c.read(file)
	fm, hasFM, err := frontmatter(body)
	if err != nil {
		c.report(file, 1, "frontmatter가 YAML mapping이 아니다: %v", err)
		return
	}
	base := path.Base(file)
	switch {
	case file == "index.md":
		c.checkRootIndex(file, fm, hasFM)
	case base == "index.md" || base == "log.md":
		if hasFM {
			c.report(file, 1, "루트가 아닌 %s에는 frontmatter를 두지 않는다", base)
		}
		if base == "index.md" {
			c.checkListed(file)
		}
	case isHidden(file) && base != "AGENTS.md":
		// Dot directories sit outside the OKF bundle; only their AGENTS.md stays governed.
	default:
		c.checkConcept(file, fm, hasFM)
	}
}

// checkSize measures UTF-8 bytes, so one Hangul syllable counts as three.
func (c *checker) checkSize(file string) {
	if strings.HasPrefix(file, "docs/") {
		c.checkLimit(file, c.size(file), docsDocumentLimit, "docs 문서")
	}
	if path.Base(file) != "AGENTS.md" {
		return
	}
	if file == "AGENTS.md" {
		c.checkLimit(file, c.size(file), rootAgentsLimit, "루트 AGENTS.md")
	} else {
		c.checkLimit(file, c.size(file), subdirAgentsLimit, "하위 AGENTS.md")
	}
	chain := c.size(file)
	for dir := path.Dir(file); dir != "."; {
		dir = path.Dir(dir)
		if ancestor := path.Join(dir, "AGENTS.md"); slices.Contains(c.files, ancestor) {
			chain += c.size(ancestor)
		}
	}
	c.checkLimit(file, chain, agentsChainLimit, "루트부터 이 파일까지의 AGENTS.md 합계")
}

func (c *checker) checkLimit(file string, size, limit int64, what string) {
	if size > limit {
		c.report(file, 0, "%s가 %d바이트로 한도 %d바이트(%d KiB)를 넘는다; 세부 내용을 다른 문서로 나누고 링크한다", what, size, limit, limit/kib)
	}
}

func (c *checker) size(file string) int64 {
	info, err := fs.Stat(c.repo, file)
	if err != nil {
		c.report(file, 0, "크기 확인 실패: %v", err)
		return 0
	}
	return info.Size()
}

func (c *checker) checkRootIndex(file string, fm *yaml.Node, hasFM bool) {
	if !hasFM {
		c.report(file, 1, "루트 index.md에 okf_version frontmatter가 없다")
		return
	}
	for _, kv := range pairs(fm) {
		if !slices.Contains(rootIndexKeys, kv.key) && !strings.HasPrefix(kv.key, "x-") {
			c.report(file, kv.line, "루트 index.md에 허용되지 않은 키 %q", kv.key)
		}
	}
	v := lookup(fm, "okf_version")
	if v == nil || v.Tag != "!!str" || v.Value != okfVersion {
		c.report(file, 1, "okf_version은 따옴표로 감싼 %q여야 한다", okfVersion)
	}
}

func (c *checker) checkConcept(file string, fm *yaml.Node, hasFM bool) {
	if !hasFM {
		c.report(file, 1, "frontmatter(type, title, description)가 없다")
		return
	}
	last := -1
	for _, kv := range pairs(fm) {
		if strings.HasPrefix(kv.key, "x-") {
			continue
		}
		i := slices.Index(conceptKeyOrder, kv.key)
		if i < 0 {
			c.report(file, kv.line, "허용되지 않은 키 %q (확장 키는 x-<producer>-<name>)", kv.key)
			continue
		}
		if i < last {
			c.report(file, kv.line, "키 순서는 %s", strings.Join(conceptKeyOrder, ", "))
		}
		last = i
	}
	for _, key := range []string{"type", "title", "description"} {
		if v := lookup(fm, key); v == nil || v.Kind != yaml.ScalarNode || strings.TrimSpace(v.Value) == "" {
			c.report(file, 1, "%s가 비어 있다", key)
		}
	}
	if v := lookup(fm, "tags"); v != nil && v.Kind != yaml.SequenceNode {
		c.report(file, v.Line, "tags는 YAML list여야 한다")
	}
	if v := lookup(fm, "status"); v != nil && !slices.Contains(statusValues, v.Value) {
		c.report(file, v.Line, "status는 %s 중 하나다", strings.Join(statusValues, ", "))
	}
	if want := expectedType(file); want == "" {
		c.report(file, 1, "이 경로의 type 어휘가 없다; docs/architecture/agent-workflow.md#okf-format에 추가한다")
	} else if got := scalar(fm, "type"); got != want {
		c.report(file, 1, "type은 %q여야 한다 (현재 %q)", want, got)
	}
	c.checkIndexEntry(file, scalar(fm, "title"), scalar(fm, "description"))
}

// checkIndexEntry requires the exact OKF index bullet in the nearest ancestor index.md.
func (c *checker) checkIndexEntry(file, title, description string) {
	index, ok := c.nearestIndex(path.Dir(file))
	if !ok {
		c.report(file, 0, "상위 index.md가 없다")
		return
	}
	want := fmt.Sprintf("* [%s](%s) - %s", title, relPath(path.Dir(index), file), description)
	if !slices.Contains(strings.Split(c.read(index), "\n"), want) {
		c.report(index, 0, "%s 항목이 없거나 frontmatter와 다르다; 기대값: %s", file, want)
	}
}

// checkListed requires a subdirectory index.md to be linked from the nearest ancestor index.md.
func (c *checker) checkListed(index string) {
	dir := path.Dir(index)
	parent, ok := c.nearestIndex(path.Dir(dir))
	if !ok {
		return
	}
	for _, line := range strings.Split(c.read(parent), "\n") {
		m := indexEntryRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		target := path.Join(path.Dir(parent), m[1])
		if target == index || target == dir {
			return
		}
	}
	c.report(parent, 0, "하위 인덱스 %s 항목이 없다", index)
}

func (c *checker) nearestIndex(dir string) (string, bool) {
	for {
		candidate := path.Join(dir, "index.md")
		if slices.Contains(c.files, candidate) {
			return candidate, true
		}
		if dir == "." || dir == "/" {
			return "", false
		}
		dir = path.Dir(dir)
	}
}

func (c *checker) checkReferences(file string) {
	data, err := fs.ReadFile(c.repo, file)
	if err != nil || bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return
	}
	for _, loc := range headingQuoteRe.FindAllIndex(data, -1) {
		c.report(file, 1+bytes.Count(data[:loc[0]], []byte("\n")), "제목 인용 참조 대신 `path#anchor`를 쓴다: %q", data[loc[0]:loc[1]])
	}
	isMD := strings.HasSuffix(file, ".md")
	seen := map[string]bool{}
	inFence := false
	for i, line := range strings.Split(string(data), "\n") {
		n := i + 1
		if isMD && strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		// Inline code shows example syntax, so only prose defines anchors and links.
		prose := line
		if isMD {
			prose = codeSpanRe.ReplaceAllString(line, "``")
		}
		for _, m := range anchorDefRe.FindAllStringSubmatch(prose, -1) {
			if !anchorIDRe.MatchString(m[1]) {
				c.report(file, n, "anchor id %q는 소문자 kebab-case여야 한다", m[1])
			}
			if seen[m[1]] {
				c.report(file, n, "anchor id %q가 중복된다", m[1])
			}
			seen[m[1]] = true
		}
		rest := line
		if isMD {
			for _, m := range mdLinkRe.FindAllStringSubmatch(prose, -1) {
				c.checkMarkdownLink(file, n, m[1])
			}
			rest = mdLinkRe.ReplaceAllString(rest, "[]")
		}
		rest = anchorDefRe.ReplaceAllString(rest, "")
		for _, m := range pathAnchorRe.FindAllStringSubmatchIndex(rest, -1) {
			if m[0] > 0 && strings.ContainsRune("/:", rune(rest[m[0]-1])) || lineAnchorRe.MatchString(rest[m[4]:m[5]]) {
				continue
			}
			c.checkTarget(file, n, rest[m[2]:m[3]], rest[m[4]:m[5]])
		}
		rest = pathAnchorRe.ReplaceAllStringFunc(rest, func(ref string) string {
			if lineAnchorRe.MatchString(ref[strings.LastIndex(ref, "#")+1:]) {
				return ref
			}
			return ""
		})
		for _, f := range forbiddenRefs {
			if f.re.MatchString(rest) {
				c.report(file, n, "%s: %q", f.msg, f.re.FindString(rest))
			}
		}
	}
}

func (c *checker) checkMarkdownLink(file string, line int, target string) {
	if urlSchemeRe.MatchString(target) {
		return
	}
	if anchor, ok := strings.CutPrefix(target, "#"); ok {
		c.checkTarget(file, line, file, anchor)
		return
	}
	p, anchor, _ := strings.Cut(target, "#")
	if strings.HasPrefix(p, "/") {
		p = strings.TrimPrefix(p, "/")
	} else {
		p = path.Join(path.Dir(file), p)
	}
	if anchor == "" {
		if _, err := fs.Stat(c.repo, path.Clean(p)); err != nil {
			c.report(file, line, "링크 대상 %s가 없다", target)
		}
		return
	}
	c.checkTarget(file, line, path.Clean(p), anchor)
}

// checkTarget resolves file#anchor: Markdown files need an <a id> marker, other files need the symbol as a word.
func (c *checker) checkTarget(file string, line int, target, anchor string) {
	data, err := fs.ReadFile(c.repo, target)
	if err != nil {
		c.report(file, line, "참조 대상 파일 %s가 없다", target)
		return
	}
	if strings.HasSuffix(target, ".md") {
		for _, m := range anchorDefRe.FindAllStringSubmatch(string(data), -1) {
			if m[1] == anchor {
				return
			}
		}
		c.report(file, line, "%s에 <a id=%q></a>가 없다", target, anchor)
		return
	}
	if !regexp.MustCompile(`\b` + regexp.QuoteMeta(anchor) + `\b`).Match(data) {
		c.report(file, line, "%s에 심볼 %s가 없다", target, anchor)
	}
}

func frontmatter(body string) (*yaml.Node, bool, error) {
	if !strings.HasPrefix(body, "---\n") {
		return nil, false, nil
	}
	end := strings.Index(body[4:], "\n---\n")
	if end < 0 {
		return nil, true, fmt.Errorf("닫는 --- 가 없다")
	}
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(body[4:4+end+1]), &doc); err != nil {
		return nil, true, err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, true, fmt.Errorf("mapping이 아니다")
	}
	return doc.Content[0], true, nil
}

type keyValue struct {
	key  string
	line int
}

func pairs(m *yaml.Node) []keyValue {
	var out []keyValue
	for i := 0; i+1 < len(m.Content); i += 2 {
		// YAML positions count from the line after the opening --- marker.
		out = append(out, keyValue{m.Content[i].Value, m.Content[i].Line + 1})
	}
	return out
}

func lookup(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func scalar(m *yaml.Node, key string) string {
	if v := lookup(m, key); v != nil {
		return v.Value
	}
	return ""
}

func expectedType(file string) string {
	if file == "README.md" {
		return "Project"
	}
	if path.Base(file) == "AGENTS.md" {
		return "Agent Guide"
	}
	for _, t := range typeByPathPrefix {
		if strings.HasPrefix(file, t.prefix) {
			return t.typ
		}
	}
	return ""
}

func isHidden(file string) bool {
	for _, seg := range strings.Split(file, "/") {
		if strings.HasPrefix(seg, ".") {
			return true
		}
	}
	return false
}

func relPath(fromDir, to string) string {
	if fromDir == "." {
		return to
	}
	from := strings.Split(fromDir, "/")
	parts := strings.Split(to, "/")
	i := 0
	for i < len(from) && i < len(parts)-1 && from[i] == parts[i] {
		i++
	}
	return strings.Repeat("../", len(from)-i) + strings.Join(parts[i:], "/")
}
