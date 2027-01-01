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
		{"leading initial", "Heritage names A. Loudon Snowden, the Director's nephew.", Options{}, Initial},
		{"middle initial", "It was signed by Jacob B. Eckfeldt.", Options{}, Initial},
		{"initials without stops", "The last was R A McClure.", Options{}, Initial},
		{"short question", "They used a new reverse die. Who did it? P C G S names Theodore Eckfeldt.", Options{}, ShortQuestion},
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

func TestInitials(t *testing.T) {
	tests := []struct {
		text string
		want []initialName
	}{
		{"Heritage names A. Loudon Snowden, the Director's nephew.", []initialName{{"A. Loudon Snowden", "Loudon Snowden"}}},
		{"It was signed by Jacob B. Eckfeldt.", []initialName{{"Jacob B. Eckfeldt", "Jacob Eckfeldt"}}},
		{"The last was R A McClure.", []initialName{{"R A McClure", "McClure"}}},
		{"Three signed: A. Loudon Snowden, Jacob B. Eckfeldt, and R A McClure.", []initialName{{"A. Loudon Snowden", "Loudon Snowden"}, {"Jacob B. Eckfeldt", "Jacob Eckfeldt"}, {"R A McClure", "McClure"}}},
		{"B. Max Mehl named it in nineteen forty-one.", []initialName{{"B. Max Mehl", "Max Mehl"}}},
		{"It came from E. Harrison Sanford's collection.", []initialName{{"E. Harrison Sanford's", "Harrison Sanford's"}}},
		{"W. S. W. Ruschenberger carried it.", []initialName{{"W. S. W. Ruschenberger", "Ruschenberger"}}},
		{"J. W. Haseltine sold it.", []initialName{{"J. W. Haseltine", "Haseltine"}}},
		// Not initials in a name.
		{"P C G S names Theodore Eckfeldt as the likely suspect.", nil},
		{"A Mint officer struck it.", nil},
		{"Then I Saw it too.", nil},
		{"It sold at the U.S. Mint.", nil},
		{"Class I and Class II look alike.", nil},
		{"Plan B failed.", nil},
		// A letter ending a sentence.
		{"They named the dies X and Y. Reverse X struck Class One.", nil},
		{"STATES stands further left on Reverse Y. Heritage and Stack's Bowers agree.", nil},
		{"The electrotypes show Reverse Y. Here are the tops.", nil},
		{"It was listed as H K eleven E. Since then it moved.", nil},
		{"Third, N G C. The grading service agrees.", nil},
		{"World War I. Then peace came.", nil},
		{"The dies went to the U S Army in Manila.", nil},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			if got := initials(tt.text); !slices.Equal(got, tt.want) {
				t.Fatalf("initials = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAbbreviations(t *testing.T) {
	for _, c := range []struct {
		s    string
		want []string
	}{
		{"A California collector, Dr. Charles Spiers, had it by eighteen sixty.", []string{"Dr."}},
		{"It was the gem of Mr. Mickley's collection, and Mrs. Stickney kept it.", []string{"Mr.", "Mrs."}},
		{"Dr Spiers had it.", []string{"Dr"}},
		{"It went to Kach & Co. of Vienna, then to Chapman Bros.", []string{"Co.", "Bros."}},
		{"Dr. Spiers and Dr. Calvert both had one.", []string{"Dr."}},
		{"The coins sold in St. Louis, near Mt. Vernon.", []string{"St.", "Mt."}},
		{"Doctor Charles Spiers had it.", nil},
		{"The doctor in St Louis had it.", []string{"St"}},
		{"He was a doctor, Dr by training only.", nil},
		{"Its mint mark is small.", nil},
	} {
		var got []string
		for _, a := range abbreviationsIn(c.s) {
			got = append(got, a.written)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%q: got %q, want %q", c.s, got, c.want)
		}
	}
}

func TestShortQuestion(t *testing.T) {
	for _, s := range []string{"Who did it?", "But which one?", "Why?", `"Who were they?"`} {
		if !isShortQuestion(s) {
			t.Errorf("%q not reported", s)
		}
	}
	for _, s := range []string{"So how do you tell them apart?", "Who did it.", "As for who did it, P C G S names Eckfeldt."} {
		if isShortQuestion(s) {
			t.Errorf("%q reported", s)
		}
	}
}
