package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/academyosio/course-spec/internal/testcourse"
)

func TestNarrationText(t *testing.T) {
	out, err := run(t, "narration", testcourse.Source())
	if err != nil || !strings.Contains(out, "narration findings") {
		t.Fatalf("out = %q, err = %v", out, err)
	}
}

func TestNarrationFindingsJSONAndFail(t *testing.T) {
	dir := testcourse.Copy(t)
	decks, err := filepath.Glob(filepath.Join(dir, "sections", "*", "deck", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if len(decks) == 0 {
		t.Fatal("no deck in the test course")
	}
	data, err := os.ReadFile(decks[0])
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(data), `data-vo="`, `data-vo="It costs $5; see below. `, 1)
	if edited == string(data) {
		t.Fatal("no data-vo in the deck")
	}
	if err := os.WriteFile(decks[0], []byte(edited), 0o600); err != nil { //nolint:gosec // a deck in the test's own copy of the course
		t.Fatal(err)
	}

	out, err := run(t, "narration", "--format", "json", dir)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	var v struct {
		Courses []struct {
			Findings int `json:"findings"`
			Decks    []struct {
				Findings []struct {
					Rule string `json:"rule"`
				} `json:"findings"`
			} `json:"decks"`
		} `json:"courses"`
	}
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	rules := map[string]bool{}
	for _, d := range v.Courses[0].Decks {
		for _, f := range d.Findings {
			rules[f.Rule] = true
		}
	}
	for _, r := range []string{"symbol", "unspoken-punctuation", "written-phrase"} {
		if !rules[r] {
			t.Errorf("missing %s in %v", r, rules)
		}
	}

	if _, err := run(t, "narration", "--fail", dir); !errors.Is(err, errNarration) {
		t.Fatalf("--fail err = %v", err)
	}
	if _, err := run(t, "narration", "--skip", "nope", dir); err == nil {
		t.Fatal("unknown rule accepted")
	}
}
