package importer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSecondDomainFixture(t *testing.T) {
	manifest, err := Load("../../../tests/integration/testdata/second-domain")
	if err != nil {
		t.Fatal(err)
	}
	counts := manifest.Counts()
	if counts["domains"] != 2 || counts["paths"] != 2 || counts["courses"] != 1 || counts["lessons"] != 1 {
		t.Fatalf("unexpected manifest counts %v", counts)
	}

	lesson := manifest.Courses[0].Modules[0].Lessons[0]
	for _, locale := range locales {
		if lesson.Translations[locale].body == "" {
			t.Errorf("missing Markdown for %s", locale)
		}
	}
}

func TestContentPathCannotEscapeRoot(t *testing.T) {
	parent := t.TempDir()
	inside := filepath.Join(parent, "inside")
	if err := os.Mkdir(inside, 0o700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(parent, "outside.md")
	if err := os.WriteFile(outside, []byte("outside text"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(inside, "symlink.md")); err != nil {
		t.Fatal(err)
	}

	root, err := os.OpenRoot(inside)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for _, path := range []string{"../outside.md", outside, "symlink.md"} {
		if _, err := readFile(root, path); err == nil {
			t.Errorf("accepted a read outside the root: %s", path)
		}
	}
}

func TestValidateMarkdown(t *testing.T) {
	for _, body := range []string{
		"<img src=placeholder>",
		"[source](javascript:example)",
		"![image](https://example.com/pixel.png)",
		"```\nmissing close",
	} {
		if validMarkdown(body) {
			t.Errorf("accepted unsafe or malformed Markdown %q", body)
		}
	}
	if !validMarkdown("## Topic\n\n[Source](https://example.com/)\n\n```\nx < 2\n```\n") {
		t.Fatal("rejected safe headings, HTTPS links, or fenced code")
	}
}

func TestValidateGraphRejectsCycles(t *testing.T) {
	if err := validateGraph(map[string][]string{"A": {"B"}, "B": {"A"}}); err == nil {
		t.Fatal("accepted a prerequisite cycle")
	}
}
