// Package narration checks narration style: what a listener can't follow or
// a text-to-speech voice reads badly. The checks are deterministic and need
// no network or model access. They implement the rules in
// docs/guides/narration-style.md that a program can judge; the narration
// agents in github.com/academyosio/agent-team-course review the rest.
package narration

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/academyosio/course-spec/deck"
)

// Rules.
const (
	LongSentence        = "long-sentence"
	LongSlide           = "long-slide"
	UnspokenPunctuation = "unspoken-punctuation"
	ColonList           = "colon-list"
	LongList            = "long-list"
	Symbol              = "symbol"
	WrittenPhrase       = "written-phrase"
	RepeatedOpener      = "repeated-opener"
	Initial             = "initial"
	ShortQuestion       = "short-question"
	Abbreviation        = "abbreviation"
	Digits              = "digits"
	// SlideCopy and SlideBullets, in slide.go, compare narration with its slide.
)

// AllRules lists every rule, in report order.
var AllRules = []string{LongSentence, LongSlide, UnspokenPunctuation, ColonList, LongList, Symbol, WrittenPhrase, Abbreviation, RepeatedOpener, Initial, ShortQuestion, SlideHeading, SlideCopy, SlideBullets, Digits}

// DefaultRules are the rules on unless Options says otherwise.
var DefaultRules = []string{LongSentence, LongSlide, UnspokenPunctuation, ColonList, LongList, Symbol, WrittenPhrase, Abbreviation, RepeatedOpener, Initial, ShortQuestion, SlideHeading, SlideCopy}

// Default limits.
const (
	DefaultMaxWords      = 25
	DefaultMaxSlideWords = 170
)

// Options adjusts the checks. The zero value checks the default rules with
// the default limits.
type Options struct {
	// MaxWords is the longest sentence allowed, in words.
	MaxWords int
	// MaxSlideWords is the longest slide narration allowed, in words.
	MaxSlideWords int
	// Rules adds rules that are off by default, such as Digits and SlideBullets.
	Rules []string
	// Skip turns rules off.
	Skip []string
}

// Finding is one narration style problem.
type Finding struct {
	// Rule names the check, such as "long-sentence".
	Rule string `json:"rule"`
	// Slide is the slide's data-id.
	Slide string `json:"slide"`
	// Sentence is the sentence the finding is about; empty for a whole slide.
	Sentence string `json:"sentence,omitempty"`
	Message  string `json:"message"`
	Fix      string `json:"fix"`
}

func (f Finding) String() string {
	s := fmt.Sprintf("#%s: %s [%s]", f.Slide, f.Message, f.Rule)
	if f.Sentence != "" {
		s += fmt.Sprintf("\n  %q", f.Sentence)
	}
	return s + "\n  fix: " + f.Fix
}

// Validate reports an unknown rule name in o.
func (o Options) Validate() error {
	for _, r := range slices.Concat(o.Rules, o.Skip) {
		if !slices.Contains(AllRules, r) {
			return fmt.Errorf("unknown narration rule %q; rules are %s", r, strings.Join(AllRules, ", "))
		}
	}
	return nil
}

func (o Options) enabled(rule string) bool {
	if slices.Contains(o.Skip, rule) {
		return false
	}
	return slices.Contains(DefaultRules, rule) || slices.Contains(o.Rules, rule)
}

func (o Options) maxWords() int {
	if o.MaxWords > 0 {
		return o.MaxWords
	}
	return DefaultMaxWords
}

func (o Options) maxSlideWords() int {
	if o.MaxSlideWords > 0 {
		return o.MaxSlideWords
	}
	return DefaultMaxSlideWords
}

// CheckDeck checks the default-language narration of every slide in d,
// including the slide rules, which compare narration with its slide.
func CheckDeck(d *deck.Deck, o Options) []Finding {
	var fs []Finding
	for _, sl := range d.Slides {
		fs = append(fs, Check(sl.ID, sl.Narration, o)...)
		fs = append(fs, checkSlide(sl, o)...)
	}
	return fs
}

// Check checks one slide's narration, with [PAUSE:ms] directives already
// removed, as the deck package reads it.
func Check(slide, text string, o Options) []Finding {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	var fs []Finding
	add := func(rule, sentence, msg, fix string) {
		if o.enabled(rule) {
			fs = append(fs, Finding{Rule: rule, Slide: slide, Sentence: sentence, Message: msg, Fix: fix})
		}
	}
	if n := countWords(text); n > o.maxSlideWords() {
		add(LongSlide, "", fmt.Sprintf("the slide's narration is %d words, over %d", n, o.maxSlideWords()),
			"split the slide, or let the slide carry details the narration repeats")
	}
	sentences := Sentences(text)
	for i, s := range sentences {
		if n := countWords(s); n > o.maxWords() {
			add(LongSentence, s, fmt.Sprintf("%d words, over %d", n, o.maxWords()),
				"split it into sentences of one idea each")
		}
		if cs := found(s, ";()[]/→"); cs != "" {
			add(UnspokenPunctuation, s, "punctuation a listener can't hear: "+cs,
				"say it with words, or split the sentence")
		}
		if isColonList(s) {
			add(ColonList, s, "a colon introduces a list", "say how many there are, then give each in its own sentence")
		} else if isLongList(s) {
			add(LongList, s, "four or more items in one sentence", "keep spoken lists to three, or break them into sentences")
		}
		if cs := found(s, "$%&#@+=<>"); cs != "" {
			add(Symbol, s, "symbols a voice may misread: "+cs, "write them as words: dollars, percent, and")
		}
		if p := writtenPhrase(s); p != "" {
			add(WrittenPhrase, s, fmt.Sprintf("%q reads like writing", p), "say it the way a person would")
		}
		for _, a := range abbreviationsIn(s) {
			add(Abbreviation, s, fmt.Sprintf("an abbreviation a voice may read as written: %q", a.written),
				fmt.Sprintf("write it out: %s", a.spoken))
		}
		for _, n := range initials(s) {
			add(Initial, s, fmt.Sprintf("an initial in a name: %q", n.said),
				fmt.Sprintf("leave the initial out: %q", n.without))
		}
		if isShortQuestion(s) {
			add(ShortQuestion, s, fmt.Sprintf("a short question on its own sounds like a heading read aloud: %q", s),
				"fold the question into its answer, as a person would (\"As for who did it, …\"), or ask it within a longer sentence")
		}
		if strings.ContainsFunc(s, unicode.IsDigit) {
			add(Digits, s, "digits, which voices read inconsistently", "write the number the way it should be said")
		}
		if i >= 2 {
			w := firstWord(s)
			if w != "" && w == firstWord(sentences[i-1]) && w == firstWord(sentences[i-2]) {
				add(RepeatedOpener, s, fmt.Sprintf("three sentences in a row start with %q", w), "vary how the sentences begin")
			}
		}
	}
	return fs
}

func countWords(s string) int { return len(strings.Fields(s)) }

// found returns the characters of set that occur in s, space-separated.
func found(s, set string) string {
	var out []string
	for _, r := range set {
		if strings.ContainsRune(s, r) {
			out = append(out, string(r))
		}
	}
	return strings.Join(out, " ")
}

// isColonList reports a colon followed by three or more comma-separated
// items, the last joined by "and" or "or".
func isColonList(s string) bool {
	_, after, ok := strings.Cut(s, ":")
	if !ok {
		return false
	}
	parts := strings.Split(after, ",")
	if len(parts) < 3 {
		return false
	}
	last := strings.TrimSpace(parts[len(parts)-1])
	return strings.HasPrefix(last, "and ") || strings.HasPrefix(last, "or ")
}

// isLongList reports a sentence with four or more short comma-separated
// items, the last joined by "and" or "or".
func isLongList(s string) bool {
	parts := strings.Split(s, ",")
	if len(parts) < 4 {
		return false
	}
	last := strings.TrimSpace(parts[len(parts)-1])
	if !strings.HasPrefix(last, "and ") && !strings.HasPrefix(last, "or ") {
		return false
	}
	short := 0
	for _, p := range parts[1:] {
		if countWords(p) <= 5 {
			short++
		}
	}
	return short >= 3
}

var writtenPhrases = regexp.MustCompile(`(?i)\b(the former|the latter|respectively|as follows|see below|see above|e\.g\.|i\.e\.|etc\.)`)

func writtenPhrase(s string) string { return writtenPhrases.FindString(s) }

func firstWord(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 {
		return ""
	}
	return strings.ToLower(strings.TrimFunc(f[0], func(r rune) bool { return !unicode.IsLetter(r) }))
}

// abbreviations don't end a sentence: titles and the like that come
// before a name or another word.
var abbreviations = []string{"dr.", "mr.", "mrs.", "ms.", "st.", "jr.", "sr.", "vs.", "u.s.",
	"prof.", "rev.", "gen.", "col.", "capt.", "lt.", "sgt.", "gov.", "sen.", "rep.", "hon.", "mt.", "ft."}

// spokenAbbreviations maps each abbreviation the abbreviation rule reports
// to how it is said. Written phrases such as "e.g." and "etc." are the
// written-phrase rule's.
var spokenAbbreviations = map[string]string{
	"Dr.": `"Doctor"`, "Mr.": `"Mister"`, "Mrs.": `"Missus"`, "Ms.": `the name without the title, or "Miss" or "Missus" as meant`,
	"Messrs.": `"Messieurs", or name each`, "St.": `"Saint" or "Street"`, "Jr.": `"Junior"`, "Sr.": `"Senior"`,
	"Prof.": `"Professor"`, "Rev.": `"Reverend"`, "Gen.": `"General"`, "Col.": `"Colonel"`, "Capt.": `"Captain"`,
	"Lt.": `"Lieutenant"`, "Sgt.": `"Sergeant"`, "Gov.": `"Governor"`, "Sen.": `"Senator"`, "Rep.": `"Representative"`,
	"Hon.": `"Honorable"`, "Mt.": `"Mount"`, "Ft.": `"Fort"`, "Co.": `"Company"`, "Inc.": `"Incorporated"`,
	"Bros.": `"Brothers"`, "vs.": `"versus"`, "approx.": `"about"`,
}

// titles are abbreviations also written without a full stop, as in
// British usage ("Dr Spiers"); without one they count only before a name.
var titles = map[string]string{"Dr": "Dr.", "Mr": "Mr.", "Mrs": "Mrs.", "Ms": "Ms.", "St": "St."}

// abbreviation is one found in a sentence: written as the narration has
// it, and spoken as the fix suggests.
type abbreviation struct {
	written, spoken string
}

// abbreviationsIn finds abbreviations a voice may read letter by letter or
// as written, each once.
func abbreviationsIn(s string) []abbreviation {
	var out []abbreviation
	seen := map[string]bool{}
	words := strings.Fields(s)
	for i, w := range words {
		t := strings.TrimLeft(w, `("'“‘`)
		t = strings.TrimRight(t, `,;:"'”’)`)
		key := t
		if full, ok := titles[t]; ok {
			if i+1 >= len(words) || !startsUpper(words[i+1]) {
				continue
			}
			key = full
		}
		spoken, ok := spokenAbbreviations[key]
		if !ok || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, abbreviation{written: t, spoken: spoken})
	}
	return out
}

func startsUpper(w string) bool {
	for _, r := range w {
		return unicode.IsUpper(r)
	}
	return false
}

// Sentences splits narration into sentences: each ends at ".", "!" or "?"
// followed by a space or the end of the text, except after a common
// abbreviation or a single capital initial.
func Sentences(text string) []string {
	var out []string
	words := strings.Fields(text)
	start := 0
	for i, w := range words {
		if !endsSentence(w) {
			continue
		}
		out = append(out, strings.Join(words[start:i+1], " "))
		start = i + 1
	}
	if start < len(words) {
		out = append(out, strings.Join(words[start:], " "))
	}
	return out
}

func endsSentence(w string) bool {
	t := strings.TrimRight(w, `"'”’)`)
	if t == "" {
		return false
	}
	switch t[len(t)-1] {
	case '!', '?':
		return true
	case '.':
	default:
		return false
	}
	if slices.Contains(abbreviations, strings.ToLower(t)) {
		return false
	}
	// A single capital initial, such as the "B." of "B. Max Mehl".
	r := []rune(t)
	return len(r) != 2 || !unicode.IsUpper(r[0])
}

// initialName is a name spoken with initials: said is how the narration
// says it, such as "A. Loudon Snowden", and without is the name with its
// initials left out, "Loudon Snowden".
type initialName struct {
	said, without string
}

// initials finds names spoken with initials. An initial is a capital
// letter with or without a full stop: "A. Loudon Snowden", "Jacob B.
// Eckfeldt", "R A McClure". It counts when the letters are a name's:
//
//   - two or more initials with full stops before a name ("J. P. Lyman");
//   - two initials without them before a name ("R A McClure"), except "U S";
//   - one initial between two names ("Jacob B. Eckfeldt"), or before two
//     names ("A. Loudon Snowden").
//
// A capital letter and a full stop may also end a sentence ("named X and
// Y. Reverse X struck…"), so a single initial needs names on both sides or
// two names after it, and a name is never a word that opens sentences, such
// as "Here" or "The", nor a label such as "Reverse" in "Reverse Y". A lone
// "A" or "I" without a full stop is a word, and a run of three or more
// letters without full stops is a spelled-out abbreviation ("P C G S").
func initials(s string) []initialName {
	words := strings.Fields(s)
	name := func(k int) bool { return k >= 0 && k < len(words) && isNameWord(words[k]) }
	var out []initialName
	for i := 0; i < len(words); {
		j, dots := i, 0
		for j < len(words) {
			d, ok := initialWord(words[j])
			if !ok {
				break
			}
			if d {
				dots++
			}
			j++
		}
		n := j - i
		if n == 0 {
			i++
			continue
		}
		before := name(i-1) && !isLabel(words[i-1])
		twoAfter := name(j) && name(j+1)
		var ok bool
		switch {
		case !name(j):
		case n >= 2 && dots == n:
			ok = true
		case n == 2 && dots == 0:
			ok = strings.Trim(strings.Join(words[i:j], " "), `"'“”‘’`) != "U S"
		case n == 1:
			ok = (dots == 1 || !isWordLetter(words[i])) && (before || twoAfter)
		}
		if ok {
			from, to := i, j
			if before && n == 1 {
				from = i - 1
			} else if twoAfter {
				to = j + 1
			}
			said := words[from : to+1]
			without := slices.Concat(words[from:i], words[j:to+1])
			out = append(out, initialName{said: trimName(strings.Join(said, " ")), without: trimName(strings.Join(without, " "))})
		}
		i = j
	}
	return out
}

// initialWord reports whether w is an initial, and whether it has a full
// stop. Quotation marks around it don't count.
func initialWord(w string) (dotted, ok bool) {
	r := []rune(strings.Trim(w, `"'“”‘’`))
	switch {
	case len(r) == 2 && unicode.IsUpper(r[0]) && r[1] == '.':
		return true, true
	case len(r) == 1 && unicode.IsUpper(r[0]):
		return false, true
	}
	return false, false
}

// isWordLetter reports a capital letter that is also an English word.
func isWordLetter(w string) bool {
	t := strings.Trim(w, `"'“”‘’`)
	return t == "A" || t == "I"
}

// isNameWord reports a capitalized word with a lowercase letter, such as
// "Snowden" or "McClure", that isn't a word sentences open with.
func isNameWord(w string) bool {
	t := strings.Trim(w, `"'“”‘’,.;:!?)`)
	r := []rune(t)
	if len(r) < 2 || !unicode.IsUpper(r[0]) || !strings.ContainsFunc(string(r[1:]), unicode.IsLower) {
		return false
	}
	lower := strings.ToLower(t)
	return !stopWords[lower] && !openers[lower]
}

// openers are capitalized words that usually open a sentence rather than
// name someone, beside the stop words.
var openers = map[string]bool{}

// labels are words a letter follows as a label, as in "Reverse Y".
var labels = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`after all also before both but each here how if in later next no not now on once one
		so some still then though today two what when where while why yet`) {
		openers[w] = true
	}
	for _, w := range strings.Fields(`appendix class die exhibit figure grade group letter lot model number obverse option
		part plan plate reverse row section series type variety version`) {
		labels[w] = true
	}
}

// isLabel reports a word a letter follows as a label.
func isLabel(w string) bool {
	return labels[strings.ToLower(strings.Trim(w, `"'“”‘’`))]
}

// trimName drops punctuation that ends the sentence or clause after a name.
func trimName(s string) string {
	return strings.TrimRight(s, `,.;:!?"'”’)`)
}

// maxShortQuestion is the most words a ShortQuestion has.
const maxShortQuestion = 4

// isShortQuestion reports a question of maxShortQuestion words or fewer
// standing as its own sentence, such as "Who did it?". Spoken between
// statements, it sounds like a heading read aloud.
func isShortQuestion(s string) bool {
	t := strings.TrimRight(s, `"'”’)`)
	return strings.HasSuffix(t, "?") && countWords(t) <= maxShortQuestion
}
