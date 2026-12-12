package narration

import (
	"slices"
	"strings"
	"testing"
)

func rules(fs []Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Rule)
	}
	return out
}

func TestSentences(t *testing.T) {
	got := Sentences(`B. Max Mehl named it in 1941. Dr. Spiers had one by 1860! Was it the U.S. Mint? It was.`)
	want := []string{"B. Max Mehl named it in 1941.", "Dr. Spiers had one by 1860!", "Was it the U.S. Mint?", "It was."}
	if !slices.Equal(got, want) {
		t.Fatalf("Sentences = %q, want %q", got, want)
	}
	if got := Sentences("No final stop"); !slices.Equal(got, []string{"No final stop"}) {
		t.Fatalf("Sentences = %q", got)
	}
}

func TestCheckClean(t *testing.T) {
	text := "A word on how we handle facts. You'll always hear where a fact comes from. When the sources disagree, we'll tell you who says what."
	if fs := Check("welcome", text, Options{}); len(fs) != 0 {
		t.Fatalf("findings = %v", fs)
	}
}

func TestCheckRules(t *testing.T) {
	tests := []struct {
		name, text string
		o          Options
		want       string
	}{
		{"long sentence", strings.Repeat("word ", 26) + "end.", Options{}, LongSentence},
		{"max words", "One two three four five six.", Options{MaxWords: 5}, LongSentence},
		{"long slide", strings.Repeat("Ten words in this sentence and that is all here. ", 18), Options{}, LongSlide},
		{"semicolon", "It was struck in 1834; it was dated 1804.", Options{}, UnspokenPunctuation},
		{"parentheses", "PCGS gives 1856 (not 1857).", Options{}, UnspokenPunctuation},
		{"colon list", "Three officials signed: Snowden, Eckfeldt, and McClure.", Options{}, ColonList},
		{"long list", "It names Snowden, Eckfeldt, McClure, and DuBois.", Options{}, LongList},
		{"symbol", "It sold for $750.", Options{}, Symbol},
		{"written phrase", "Heritage and PCGS count four and seven respectively.", Options{}, WrittenPhrase},
		{"repeated opener", "The first sold. The second sold. The third did not.", Options{}, RepeatedOpener},
		{"digits on request", "It was struck in 1834.", Options{Rules: []string{Digits}}, Digits},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rules(Check("s", tt.text, tt.o))
			if !slices.Contains(got, tt.want) {
				t.Fatalf("rules = %v, want %s", got, tt.want)
			}
		})
	}
}

func TestCheckDefaultsAndSkip(t *testing.T) {
	if got := rules(Check("s", "It was struck in 1834.", Options{})); slices.Contains(got, Digits) {
		t.Fatalf("digits is on by default: %v", got)
	}
	if got := rules(Check("s", "It sold for $750.", Options{Skip: []string{Symbol}})); slices.Contains(got, Symbol) {
		t.Fatalf("skipped rule reported: %v", got)
	}
}

func TestColonNotList(t *testing.T) {
	if isColonList("What comes next: the final assessment, and with it, the free certificate.") {
		t.Fatal("a colon before a payoff reported as a list")
	}
}

func TestLongListNotAppositives(t *testing.T) {
	// Commas around long clauses aren't a list.
	s := "In November 1834, the Secretary of State asked the Mint Director, Samuel Moore, for one of each coin then in use, and the Mint answered with new dies."
	if isLongList(s) {
		t.Fatal("appositives reported as a list")
	}
}

func TestFindingSlideAndSentence(t *testing.T) {
	fs := Check("dated-gifts", "It was struck in 1834; it was dated 1804.", Options{})
	if len(fs) != 1 || fs[0].Slide != "dated-gifts" || fs[0].Sentence != "It was struck in 1834; it was dated 1804." || fs[0].Fix == "" {
		t.Fatalf("findings = %+v", fs)
	}
	if !strings.Contains(fs[0].String(), "#dated-gifts") {
		t.Fatalf("String = %q", fs[0].String())
	}
}

func TestOptionsValidate(t *testing.T) {
	if err := (Options{Rules: []string{Digits}, Skip: []string{Symbol}}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Options{Skip: []string{"nope"}}).Validate(); err == nil {
		t.Fatal("unknown rule accepted")
	}
}
