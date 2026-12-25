package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const conceptDoc = `---
type: Plan
title: 계획
description: 계획 설명.
---

## 아키텍처 <a id="architecture"></a>

1. <a id="m2-4"></a>분석 작업
`

func validBundle() fstest.MapFS {
	return fstest.MapFS{
		"index.md":                         {Data: []byte("---\nokf_version: \"0.3\"\n---\n\n# Docs\n\n* [docs](docs/index.md) - 문서.\n")},
		"docs/index.md":                    {Data: []byte("# Plans\n\n* [계획](plans/plan.md) - 계획 설명.\n")},
		"docs/plans/plan.md":               {Data: []byte(conceptDoc)},
		"src/letters.go":                   {Data: []byte("package src\n\nfunc ScheduleLetters() {}\n")},
		".github/pull_request_template.md": {Data: []byte("## Summary\n")},
	}
}

func lintWith(t *testing.T, changes map[string]string) []problem {
	t.Helper()
	repo := validBundle()
	for name, body := range changes {
		repo[name] = &fstest.MapFile{Data: []byte(body)}
	}
	return lint(repo, slices.Sorted(maps.Keys(repo)))
}

func locations(problems []problem) []string {
	out := make([]string, 0, len(problems))
	for _, p := range problems {
		out = append(out, p.path)
	}
	return out
}

func TestValidBundlePasses(t *testing.T) {
	t.Parallel()
	// Given: OKF v0.3 규칙과 path#anchor 참조를 지킨 번들
	changes := map[string]string{
		"src/notes.go":       "package src\n\n// docs/plans/plan.md#architecture, src/letters.go#ScheduleLetters\n",
		"docs/plans/more.md": "---\ntype: Plan\ntitle: 추가\ndescription: 추가 설명.\n---\n\n## 추가 <a id=\"extra\"></a>\n\n[M2-4](plan.md#m2-4), [추가](#extra)\n\n```text\nsection 4 in a fence\n```\n",
		"docs/index.md":      "# Plans\n\n* [계획](plans/plan.md) - 계획 설명.\n* [추가](plans/more.md) - 추가 설명.\n",
	}

	// When
	problems := lintWith(t, changes)

	// Then
	if len(problems) != 0 {
		t.Fatalf("문제가 없어야 한다: %v", problems)
	}
}

func TestReferenceViolations(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"줄 번호":          "see docs/plans/plan.md:12\n",
		"GitHub 줄 앵커":   "see docs/plans/plan.md#L12\n",
		"영문 section 번호": "see section 4.4\n",
		"한글 절 번호":       "3.1절 참고\n",
		"한글 절 번호 조사":    "4.1의 초기 스키마\n",
		"줄바꿈된 제목 인용":    "(`docs/plans/plan.md`,\n\"Architecture\")\n",
		"없는 md anchor":  "docs/plans/plan.md#missing\n",
		"없는 코드 심볼":      "src/letters.go#ScheduleLetter\n",
		"없는 대상 파일":      "docs/plans/gone.md#architecture\n",
		"링크 없는 마일스톤 항목": "M2-4 전에 확인한다\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Given: 금지된 참조 형식을 담은 소스 파일
			changes := map[string]string{"src/notes.go": "package src\n\n// " + body}

			// When
			problems := lintWith(t, changes)

			// Then
			if !slices.Equal(locations(problems), []string{"src/notes.go"}) {
				t.Fatalf("src/notes.go 한 곳에서만 실패해야 한다: %v", problems)
			}
		})
	}
}

func TestMarkdownLinkViolations(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"같은 파일의 없는 anchor 링크": "[아키텍처](#nope)",
		"없는 anchor 링크":        "[아키텍처](plan.md#nope)",
		"없는 파일 링크":            "[없음](gone.md)",
	}
	for name, link := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Given: 깨진 Markdown 링크를 가진 개념 문서
			changes := map[string]string{"docs/plans/plan.md": conceptDoc + "\n" + link + "\n"}

			// When
			problems := lintWith(t, changes)

			// Then
			if !slices.Equal(locations(problems), []string{"docs/plans/plan.md"}) {
				t.Fatalf("docs/plans/plan.md 한 곳에서만 실패해야 한다: %v", problems)
			}
		})
	}
}

func TestOKFViolations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		changes map[string]string
		wantAt  string
	}{
		{"따옴표 없는 okf_version", map[string]string{"index.md": "---\nokf_version: 0.3\n---\n\n* [docs](docs/index.md) - 문서.\n"}, "index.md"},
		{"v0.2 선언", map[string]string{"index.md": "---\nokf_version: \"0.2\"\n---\n\n* [docs](docs/index.md) - 문서.\n"}, "index.md"},
		{"루트 index 미허용 키", map[string]string{"index.md": "---\nokf_version: \"0.3\"\nowner: me\n---\n\n* [docs](docs/index.md) - 문서.\n"}, "index.md"},
		{"하위 index frontmatter", map[string]string{"docs/index.md": "---\ntitle: x\n---\n\n* [계획](plans/plan.md) - 계획 설명.\n"}, "docs/index.md"},
		{"하위 index 미등록", map[string]string{"index.md": "---\nokf_version: \"0.3\"\n---\n"}, "index.md"},
		{"frontmatter 없음", map[string]string{"docs/plans/plan.md": "# 계획\n"}, "docs/plans/plan.md"},
		{"키 순서", map[string]string{"docs/plans/plan.md": "---\ntitle: 계획\ntype: Plan\ndescription: 계획 설명.\n---\n"}, "docs/plans/plan.md"},
		{"경로와 다른 type", map[string]string{"docs/plans/plan.md": "---\ntype: Architecture\ntitle: 계획\ndescription: 계획 설명.\n---\n"}, "docs/plans/plan.md"},
		{"잘못된 status", map[string]string{"docs/plans/plan.md": "---\ntype: Plan\ntitle: 계획\ndescription: 계획 설명.\nstatus: done\n---\n"}, "docs/plans/plan.md"},
		{"index 설명 불일치", map[string]string{"docs/index.md": "# Plans\n\n* [계획](plans/plan.md) - 옛 설명.\n"}, "docs/index.md"},
		{"점 디렉터리 AGENTS.md frontmatter 없음", map[string]string{".github/AGENTS.md": "# guide\n"}, ".github/AGENTS.md"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Given: OKF 규칙 하나를 어긴 번들
			// When
			problems := lintWith(t, tc.changes)

			// Then
			if !slices.Contains(locations(problems), tc.wantAt) {
				t.Fatalf("%s에서 실패해야 한다: %v", tc.wantAt, problems)
			}
		})
	}
}

func TestRelPath(t *testing.T) {
	t.Parallel()
	cases := []struct{ from, to, want string }{
		{".", "docs/a.md", "docs/a.md"},
		{"docs", "docs/plans/a.md", "plans/a.md"},
		{"docs", ".github/AGENTS.md", "../.github/AGENTS.md"},
	}
	for _, tc := range cases {
		if got := relPath(tc.from, tc.to); got != tc.want {
			t.Errorf("relPath(%q, %q) = %q, want %q", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestSizeLimits(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		sizes  map[string]int
		failAt []string
	}{
		{"docs 문서 32 KiB는 통과", map[string]int{"docs/a.md": 32 * 1024}, nil},
		{"docs 문서 32 KiB 초과", map[string]int{"docs/a.md": 32*1024 + 1}, []string{"docs/a.md"}},
		{"루트 AGENTS.md 10 KiB 초과", map[string]int{"AGENTS.md": 10*1024 + 1}, []string{"AGENTS.md"}},
		{"하위 AGENTS.md 8 KiB 초과", map[string]int{"web/AGENTS.md": 8*1024 + 1}, []string{"web/AGENTS.md"}},
		{
			"AGENTS.md 사슬 24 KiB 초과는 가장 깊은 파일에서 실패",
			map[string]int{"AGENTS.md": 9 * 1024, "a/AGENTS.md": 8 * 1024, "a/b/AGENTS.md": 7*1024 + 1, "c/AGENTS.md": 8 * 1024},
			[]string{"a/b/AGENTS.md"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Given: 지정한 크기의 문서만 있는 저장소
			repo := fstest.MapFS{}
			for name, size := range tc.sizes {
				repo[name] = &fstest.MapFile{Data: []byte(strings.Repeat("a", size))}
			}
			c := &checker{repo: repo, files: slices.Sorted(maps.Keys(repo))}

			// When
			for _, f := range c.files {
				c.checkSize(f)
			}

			// Then
			if got := locations(c.problems); !slices.Equal(got, tc.failAt) {
				t.Fatalf("실패 위치 = %v, want %v (%v)", got, tc.failAt, c.problems)
			}
		})
	}
}
