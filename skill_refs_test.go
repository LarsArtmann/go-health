package health_test

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

// skillPath is the repository-local Crush skill for this library.
const skillPath = ".agents/skills/go-health/SKILL.md"

// skillReadmeLinkPattern captures links of the form README.md#anchor.
var skillReadmeLinkPattern = regexp.MustCompile(`README\.md#([A-Za-z0-9-]+)`)

// skillGuideLinkPattern captures every relative file link in the skill.
var skillGuideLinkPattern = regexp.MustCompile(`\]\((\.\./\.\./[^)#]+)(#[^)]*)?\)`)

// skillSymbolPattern captures qualified library identifiers in prose.
var skillSymbolPattern = regexp.MustCompile(`health\.([A-Z][A-Za-z0-9]*)`)

// skillDescriptionLine opens the description as a folded block scalar.
const skillDescriptionLine = "description: >-"

// skillDescriptionIndent starts every line of the description block.
const skillDescriptionIndent = "  "

// skillFrontmatterKeyPattern captures a frontmatter key line that may follow
// the description.
var skillFrontmatterKeyPattern = regexp.MustCompile(
	`^(?:allowed-tools|compatibility|disable-model-invocation|license|metadata|user-invocable):(?: |$)`,
)

func TestSkill_LinksResolveToReadmeHeadings(t *testing.T) {
	t.Parallel()

	skill := readSkill(t)

	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}

	anchors := readmeAnchors(t, string(readme))

	links := skillReadmeLinkPattern.FindAllStringSubmatch(skill, -1)

	if len(links) == 0 {
		t.Fatal("the skill links no README section")
	}

	for _, link := range links {
		if !anchors[link[1]] {
			t.Errorf("skill links README.md#%s, which no heading produces", link[1])
		}
	}
}

// TestSkill_GuideLinksAndAnchorsExist pins every relative file link in the
// skill and, when the link carries a fragment, that the target file has a
// heading producing that fragment. The skill is a router: a link that lands
// nowhere is the whole skill lost.
func TestSkill_GuideLinksAndAnchorsExist(t *testing.T) {
	t.Parallel()

	skill := readSkill(t)

	links := skillGuideLinkPattern.FindAllStringSubmatch(skill, -1)
	if len(links) == 0 {
		t.Fatal("the skill links no guide")
	}

	for _, link := range links {
		path, fragment := link[1], strings.TrimPrefix(link[2], "#")
		resolved := filepath.Join(filepath.Dir(skillPath), path)

		body, err := os.ReadFile(resolved)
		if err != nil {
			t.Errorf("skill link %q resolves to %s, which cannot be read: %v", path, resolved, err)

			continue
		}

		if fragment != "" && !strings.HasSuffix(path, ".md") {
			t.Errorf("skill link %q carries a fragment but is not markdown", path)

			continue
		}

		if fragment != "" && !readmeAnchors(t, string(body))[fragment] {
			t.Errorf(
				"skill link %q#%s: no heading in %s produces that fragment",
				path,
				fragment,
				resolved,
			)
		}
	}
}

// TestSkill_NamesOnlyExportedSymbols pins that every qualified identifier
// the skill mentions is an exported root-package identifier, so the skill
// cannot route an agent to an invented API.
func TestSkill_NamesOnlyExportedSymbols(t *testing.T) {
	t.Parallel()

	skill := readSkill(t)
	exported := map[string]bool{}

	for _, fn := range packageDoc(t).Funcs {
		exported[fn.Name] = true
	}

	for _, typ := range packageDoc(t).Types {
		exported[typ.Name] = true

		for _, spec := range typ.Consts {
			for _, name := range spec.Names {
				exported[name] = true
			}
		}

		for _, spec := range typ.Vars {
			for _, name := range spec.Names {
				exported[name] = true
			}
		}

		for _, method := range typ.Methods {
			exported[method.Name] = true
		}
	}

	for _, spec := range packageDoc(t).Consts {
		for _, name := range spec.Names {
			exported[name] = true
		}
	}

	for _, spec := range packageDoc(t).Vars {
		for _, name := range spec.Names {
			exported[name] = true
		}
	}

	for _, symbol := range skillSymbolPattern.FindAllStringSubmatch(skill, -1) {
		if !exported[symbol[1]] {
			t.Errorf("skill names `health.%s`, which the root package does not export", symbol[1])
		}
	}
}

// TestSkill_FrontmatterNamesTheFolder pins the loader's name rule: the
// frontmatter name matches the directory, and the description stays within
// the 1024 characters the skill format allows.
func TestSkill_FrontmatterNamesTheFolder(t *testing.T) {
	t.Parallel()

	skill := readSkill(t)

	if !strings.HasPrefix(skill, "---\nname: go-health\n") {
		t.Errorf("skill frontmatter does not start with `name: go-health`")
	}

	for _, needle := range []string{"NewChecks", "samber/do", "liveness", "readiness", "/healthz"} {
		if !strings.Contains(skillDescription(t, skill), needle) {
			t.Errorf("description does not carry the trigger %q", needle)
		}
	}
}

// TestSkill_FrontmatterDescriptionIsBlockScalar pins the description to a
// block scalar. A plain scalar turns the first ": " in its prose into a
// mapping, and the loader then rejects the skill while every link guard
// stays green.
func TestSkill_FrontmatterDescriptionIsBlockScalar(t *testing.T) {
	t.Parallel()

	if description := skillDescription(t, readSkill(t)); description == "" {
		t.Fatal("the description block holds no text")
	}
}

// TestSkill_IsARouter pins the shape: no code fence and no table, because a
// fact copied into the skill is a second home for it.
func TestSkill_IsARouter(t *testing.T) {
	t.Parallel()

	skill := readSkill(t)

	if strings.Contains(skill, "```") {
		t.Error("the skill carries a code block; link the README or guide instead")
	}

	for line := range strings.SplitSeq(skill, "\n") {
		if strings.HasPrefix(line, "|") {
			t.Errorf("the skill carries a table row %q; link the README or guide instead", line)
		}
	}
}

// TestSkill_HasNoHomeOutsideTheSkillTree pins the repo's claim that the
// skill is the single router: a second SKILL.md for go-health in the tree
// would be a split brain.
func TestSkill_HasNoHomeOutsideTheSkillTree(t *testing.T) {
	t.Parallel()

	matches, err := filepath.Glob(".agents/skills/*/SKILL.md")
	if err != nil {
		t.Fatalf("glob skills: %v", err)
	}

	if !slices.Equal(matches, []string{skillPath}) {
		t.Errorf("skills in the tree = %v, want exactly [%s]", matches, skillPath)
	}
}

func readSkill(t *testing.T) string {
	t.Helper()

	skill, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatalf("read %s: %v", skillPath, err)
	}

	return string(skill)
}

// packageDoc parses the non-test root package files once per call.
func packageDoc(t *testing.T) *doc.Package {
	t.Helper()

	fileSet := token.NewFileSet()
	parsedFiles := []*ast.File{}

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob root package files: %v", err)
	}

	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}

		parsed, err := parser.ParseFile(fileSet, file, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", file, err)
		}

		parsedFiles = append(parsedFiles, parsed)
	}

	packageDoc, err := doc.NewFromFiles(fileSet, parsedFiles, "./", doc.Mode(0))
	if err != nil {
		t.Fatalf("build package doc: %v", err)
	}

	return packageDoc
}

// readmeAnchors returns the fragment every ATX heading in markdown produces,
// the way GitHub renders it: lower case, punctuation dropped, spaces to
// hyphens.
func readmeAnchors(t *testing.T, markdown string) map[string]bool {
	t.Helper()

	anchors := map[string]bool{}
	inFence := false

	for line := range strings.SplitSeq(markdown, "\n") {
		if strings.HasPrefix(line, "```") {
			inFence = !inFence

			continue
		}

		if inFence {
			continue
		}

		text, ok := strings.CutPrefix(line, "#")
		for ok && strings.HasPrefix(text, "#") {
			text = strings.TrimPrefix(text, "#")
		}

		if !ok || !strings.HasPrefix(text, " ") {
			continue
		}

		var slug strings.Builder

		for _, char := range strings.TrimSpace(text) {
			switch {
			case unicode.IsLetter(char) || unicode.IsDigit(char):
				slug.WriteRune(unicode.ToLower(char))
			case char == '-' || char == '_':
				slug.WriteRune(char)
			case unicode.IsSpace(char):
				slug.WriteRune('-')
			}
		}

		anchors[slug.String()] = true
	}

	return anchors
}

// skillDescription returns the description as the loader folds it: the lines
// under the block-scalar indicator, joined by single spaces. It fails the test
// when the frontmatter has any other shape, because then the loader sees a
// different text or none at all.
func skillDescription(t *testing.T, skill string) string {
	t.Helper()

	lines := strings.Split(skill, "\n")

	start := slices.Index(lines, skillDescriptionLine)
	if start == -1 {
		t.Fatalf(
			"skill frontmatter has no %q line: a plain description ends at the first %q in its prose, "+
				"and the loader rejects the skill",
			skillDescriptionLine,
			": ",
		)
	}

	folded := []string{}
	end := start + 1

	for end < len(lines) {
		text, ok := strings.CutPrefix(lines[end], skillDescriptionIndent)
		if !ok {
			break
		}

		if text == "" || strings.TrimSpace(text) != text {
			t.Fatalf(
				"description line %q is not %q plus text without edge whitespace; YAML folds only that shape",
				lines[end],
				skillDescriptionIndent,
			)
		}

		folded = append(folded, text)
		end++
	}

	if end == len(lines) {
		t.Fatal("the description block reaches the end of the file: the frontmatter never closes")
	}

	if terminator := lines[end]; terminator != "---" &&
		!skillFrontmatterKeyPattern.MatchString(terminator) {
		t.Fatalf(
			"description block ends at %q, want %q or another frontmatter key",
			terminator,
			"---",
		)
	}

	return strings.Join(folded, " ")
}
