package importer

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/goccy/go-yaml"
)

const (
	maxFileBytes     = 256 * 1024
	maxMarkdownBytes = 16 * 1024 * 1024
)

var (
	uuidPattern = regexp.MustCompile("^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$")
	slugPattern = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")
	locales     = []string{"en", "km", "ms", "ar"}
)

type translation struct {
	Title   string `yaml:"title"`
	Summary string `yaml:"summary"`
	File    string `yaml:"file,omitempty"`
	body    string
}

type Entry struct {
	ID           string                 `yaml:"id"`
	Slug         string                 `yaml:"slug"`
	Status       string                 `yaml:"status"`
	Order        int                    `yaml:"order"`
	Translations map[string]translation `yaml:"translations"`
}

type pathEntry struct {
	Entry    `yaml:",inline"`
	DomainID string   `yaml:"domainId"`
	Courses  []string `yaml:"courses"`
}

type courseEntry struct {
	Entry         `yaml:",inline"`
	DomainID      string        `yaml:"domainId"`
	Level         string        `yaml:"level"`
	Prerequisites []string      `yaml:"prerequisites"`
	Modules       []moduleEntry `yaml:"modules"`
}

type moduleEntry struct {
	Entry   `yaml:",inline"`
	Lessons []lessonEntry `yaml:"lessons"`
}

type lessonEntry struct {
	Entry         `yaml:",inline"`
	Minutes       int            `yaml:"estimatedMinutes"`
	Version       int            `yaml:"contentVersion"`
	ReviewedAt    string         `yaml:"reviewedAt"`
	Prerequisites []string       `yaml:"prerequisites"`
	Examples      []exampleEntry `yaml:"examples"`
}

type exampleEntry struct {
	ID           string                 `yaml:"id"`
	Type         string                 `yaml:"type"`
	Status       string                 `yaml:"status"`
	Category     *string                `yaml:"category"`
	Translations map[string]exampleText `yaml:"translations"`
}

type exampleText struct {
	Title string `yaml:"title"`
	Body  string `yaml:"body"`
}

// Manifest is a validated, domain-neutral set of catalog records.
type Manifest struct {
	Domains []Entry       `yaml:"domains"`
	Paths   []pathEntry   `yaml:"paths"`
	Courses []courseEntry `yaml:"courses"`
}

// Counts returns the number of domains, paths, courses, modules and lessons in the import.
func (m Manifest) Counts() map[string]int {
	result := map[string]int{"domains": len(m.Domains), "paths": len(m.Paths), "courses": len(m.Courses)}
	for _, course := range m.Courses {
		result["modules"] += len(course.Modules)
		for _, module := range course.Modules {
			result["lessons"] += len(module.Lessons)
		}
	}
	return result
}

// Load reads catalog.yaml and referenced Markdown beneath root and validates before any database writes.
func Load(root string) (*Manifest, error) {
	files, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer files.Close()

	raw, err := readFile(files, "catalog.yaml")
	if err != nil {
		return nil, err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(raw), yaml.Strict())
	var manifest Manifest
	if err := decoder.Decode(&manifest); err != nil {
		return nil, fmt.Errorf("decode catalog manifest: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, errors.New("catalog must contain exactly one YAML document")
	}
	if err := manifest.validate(files); err != nil {
		return nil, err
	}
	return &manifest, nil
}

func readFile(root *os.Root, name string) ([]byte, error) {
	if !filepath.IsLocal(name) {
		return nil, fmt.Errorf("invalid content path %q", name)
	}
	info, err := root.Stat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxFileBytes {
		return nil, fmt.Errorf("invalid file or size for %q", name)
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxFileBytes+1))
	if err != nil || len(data) > maxFileBytes {
		return nil, fmt.Errorf("cannot read bounded content file %q", name)
	}
	return data, nil
}

type validation struct {
	ids           map[string]bool
	slugs         map[string]bool
	root          *os.Root
	markdownBytes int
}

func (m *Manifest) validate(root *os.Root) error {
	if len(m.Domains) == 0 || len(m.Courses) == 0 {
		return errors.New("catalog must have at least one domain and course")
	}
	v := validation{ids: map[string]bool{}, slugs: map[string]bool{}, root: root}
	domains, courses := map[string]string{}, map[string]string{}
	courseEdges, lessonEdges := map[string][]string{}, map[string][]string{}
	for _, domain := range m.Domains {
		if err := v.entry(domain, "domain", "", false); err != nil {
			return err
		}
		domains[domain.ID] = domain.Status
	}
	for _, course := range m.Courses {
		if err := v.entry(course.Entry, "course", domains[course.DomainID], false); err != nil {
			return err
		}
		if !oneOf(course.Level, "beginner", "intermediate", "advanced") || len(course.Modules) > 200 {
			return fmt.Errorf("invalid course level or module count for %s", course.ID)
		}
		courses[course.ID] = course.Status
		courseEdges[course.ID] = course.Prerequisites
		if err := v.modules(course, lessonEdges); err != nil {
			return err
		}
	}
	for _, path := range m.Paths {
		if err := v.entry(path.Entry, "path", domains[path.DomainID], false); err != nil {
			return err
		}
		if len(path.Courses) > 500 {
			return fmt.Errorf("too many courses for path %s", path.ID)
		}
		seen := map[string]bool{}
		for _, course := range path.Courses {
			if courses[course] == "" || seen[course] {
				return fmt.Errorf("unknown or duplicate course %s in path %s", course, path.ID)
			}
			seen[course] = true
		}
	}
	if err := validateGraph(courseEdges); err != nil {
		return err
	}
	return validateGraph(lessonEdges)
}

func (v *validation) modules(course courseEntry, lessonEdges map[string][]string) error {
	count := 0
	for _, module := range course.Modules {
		if err := v.entry(module.Entry, course.ID, course.Status, false); err != nil {
			return err
		}
		count += len(module.Lessons)
		for _, lesson := range module.Lessons {
			if err := v.entry(lesson.Entry, module.ID, module.Status, true); err != nil {
				return err
			}
			if err := v.lesson(lesson); err != nil {
				return err
			}
			lessonEdges[lesson.ID] = lesson.Prerequisites
		}
	}
	if count > 2000 {
		return fmt.Errorf("too many lessons for course %s", course.ID)
	}
	return nil
}

func (v *validation) entry(item Entry, scope, parentStatus string, markdown bool) error {
	if !uuidPattern.MatchString(item.ID) || v.ids[item.ID] || !slugPattern.MatchString(item.Slug) ||
		v.slugs[scope+":"+item.Slug] || item.Order < 0 || !oneOf(item.Status, "draft", "published", "archived") {
		return fmt.Errorf("invalid or duplicate record %q", item.ID)
	}
	if scope != "domain" && (parentStatus == "" || item.Status == "published" && parentStatus != "published") {
		return fmt.Errorf("missing or unpublished ancestor for %s", item.ID)
	}
	v.ids[item.ID], v.slugs[scope+":"+item.Slug] = true, true

	if len(item.Translations) != len(locales) {
		return fmt.Errorf("%s requires four translations", item.ID)
	}
	for _, locale := range locales {
		text := item.Translations[locale]
		if !validText(text.Title, 300) || !validText(text.Summary, 1500) {
			return fmt.Errorf("invalid %s title or summary for %s", locale, item.ID)
		}
		if markdown {
			if filepath.Ext(text.File) != ".md" {
				return fmt.Errorf("expected Markdown file for %s/%s", item.ID, locale)
			}
			raw, err := readFile(v.root, text.File)
			if err != nil {
				return err
			}
			v.markdownBytes += len(raw)
			if v.markdownBytes > maxMarkdownBytes {
				return errors.New("total lesson Markdown exceeds the import limit")
			}
			if !validMarkdown(string(raw)) {
				return fmt.Errorf("invalid or unsafe Markdown for %s/%s", item.ID, locale)
			}
			text.body = string(raw)
			item.Translations[locale] = text
		} else if text.File != "" {
			return fmt.Errorf("only lessons may supply a Markdown file: %s", item.ID)
		}
	}
	return nil
}

func (v *validation) lesson(lesson lessonEntry) error {
	if lesson.Minutes < 1 || lesson.Version < 1 || len(lesson.Examples) > 100 {
		return fmt.Errorf("invalid lesson metadata for %s", lesson.ID)
	}
	if lesson.ReviewedAt != "" || lesson.Status == "published" {
		if _, err := time.Parse(time.DateOnly, lesson.ReviewedAt); err != nil {
			return fmt.Errorf("reviewedAt is required for publication and must be YYYY-MM-DD: %s", lesson.ID)
		}
	}
	for _, example := range lesson.Examples {
		if !uuidPattern.MatchString(example.ID) || v.ids[example.ID] ||
			!oneOf(example.Type, "text", "prompt", "code", "sql", "command", "external_link") ||
			!oneOf(example.Status, "", "published", "archived") ||
			len(example.Translations) != len(locales) || example.Category != nil && !validText(*example.Category, 80) {
			return fmt.Errorf("invalid example %q", example.ID)
		}
		v.ids[example.ID] = true
		for _, locale := range locales {
			text := example.Translations[locale]
			if !validText(text.Title, 300) || !validText(text.Body, 16000) ||
				example.Type == "external_link" && !safeLink(text.Body) {
				return fmt.Errorf("invalid %s example translation for %s", locale, example.ID)
			}
		}
	}
	return nil
}

func validateGraph(edges map[string][]string) error {
	state := map[string]uint8{}
	var visit func(string) error
	visit = func(id string) error {
		if state[id] == 1 {
			return fmt.Errorf("prerequisite cycle at %s", id)
		}
		if state[id] == 2 {
			return nil
		}
		state[id] = 1
		seen := map[string]bool{}
		for _, prerequisite := range edges[id] {
			if _, ok := edges[prerequisite]; !ok || seen[prerequisite] {
				return fmt.Errorf("unknown or duplicate prerequisite %s for %s", prerequisite, id)
			}
			seen[prerequisite] = true
			if err := visit(prerequisite); err != nil {
				return err
			}
		}
		state[id] = 2
		return nil
	}
	for id := range edges {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}

var markdownLink = regexp.MustCompile(`\[([^\[\]\n]+)\]\(([^()\s]+)\)`)

func validMarkdown(body string) bool {
	if !validText(body, maxFileBytes) {
		return false
	}
	fenced := false
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		if strings.ContainsAny(line, "<>") || strings.Contains(line, "![") {
			return false
		}
		for _, match := range markdownLink.FindAllStringSubmatch(line, -1) {
			if !safeLink(match[2]) {
				return false
			}
		}
		if strings.Contains(markdownLink.ReplaceAllString(line, ""), "](") {
			return false
		}
	}
	return !fenced
}

func safeLink(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "https" && parsed.Hostname() != "" &&
		parsed.User == nil && !strings.ContainsAny(raw, "\\ \n\r\t")
}

func validText(text string, max int) bool {
	return strings.TrimSpace(text) != "" && len(text) <= max && utf8.ValidString(text) && !strings.ContainsRune(text, 0)
}

func oneOf(value string, options ...string) bool {
	for _, option := range options {
		if value == option {
			return true
		}
	}
	return false
}
