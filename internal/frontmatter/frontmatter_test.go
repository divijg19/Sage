package frontmatter

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestSet_PreservesOtherKeysAndRoundTrips(t *testing.T) {
	in := "---\nowner: team\nkind: record\n---\n\nBody\n"
	out := Set(in, `He said: "hi"`, "decision")

	meta, body, ok := Parse(out)
	if !ok {
		t.Fatalf("expected parseable output:\n%s", out)
	}
	if meta.Title != `He said: "hi"` {
		t.Fatalf("title did not round-trip: %q", meta.Title)
	}
	if meta.Kind != "decision" {
		t.Fatalf("expected kind decision, got %q", meta.Kind)
	}
	if !strings.Contains(out, "owner: team") {
		t.Fatalf("expected unrelated key to survive:\n%s", out)
	}
	if strings.TrimSpace(body) != "Body" {
		t.Fatalf("unexpected body: %q", body)
	}
}

func TestParse_NoFrontMatterAndMalformed(t *testing.T) {
	meta, body, ok := Parse("# just body")
	if ok || meta.Title != "" || body != "# just body" {
		t.Fatalf("unexpected result for plain body: %#v %q %v", meta, body, ok)
	}

	_, body, ok = Parse("---\ntitle: [unclosed\n---\nbody")
	if !ok || !strings.Contains(body, "body") {
		t.Fatalf("malformed front matter should still yield the body, got %q %v", body, ok)
	}
}

func FuzzParse(f *testing.F) {
	f.Add("---\ntitle: hi\nkind: record\n---\nbody")
	f.Add("# just body")
	f.Add("---\ntitle: [broken\n---\nbody")
	f.Add("---\n---")

	f.Fuzz(func(t *testing.T, input string) {
		meta, body, ok := Parse(input)
		if !ok && body != input {
			t.Fatalf("without front matter the body must be the input")
		}
		if ok {
			// Re-rendering must not panic on arbitrary YAML values.
			_ = Set(body, meta.Title, meta.Kind)
		}
	})
}

func TestScalar_SingleLineRoundTrip(t *testing.T) {
	inputs := []string{
		"plain",
		"a: b",
		`quote " inside`,
		"line1\nline2",
		"  padded  ",
		"",
	}
	for _, in := range inputs {
		got := Scalar(in)
		if strings.Contains(got, "\n") {
			t.Fatalf("Scalar(%q) produced multiple lines: %q", in, got)
		}
		var back string
		if err := yaml.Unmarshal([]byte(got), &back); err != nil {
			t.Fatalf("Scalar(%q) is not valid YAML (%q): %v", in, got, err)
		}
		if back != in {
			t.Fatalf("Scalar(%q) round-tripped to %q", in, back)
		}
	}
}
