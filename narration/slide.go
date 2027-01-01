package narration

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/academyosio/course-spec/deck"
)

// Slide rules compare a slide's narration with the slide's own text, to find
// narration that reads the slide aloud instead of talking to it.
const (
	// SlideCopy finds a run of five or more words the narration repeats
	// from the slide, at least three of them ordinary words, so that a
	// shared name alone isn't reported.
	SlideCopy = "slide-copy"
	// SlideBullets finds narration that covers every bullet, two or more,
	// in the slide's order. A story told in time order can do that and
	// still sound natural, so the rule is off by default.
	SlideBullets = "slide-bullets"
	// SlideHeading finds a sentence that is only one of the slide's
	// headings, its kicker or its title, spoken as a fragment ("The first
	// keeper."), or that opens on one and a colon ("The first keeper: …").
	SlideHeading = "slide-heading"
)

// minCopyWords is the shortest run SlideCopy reports, and minCopyOrdinary
// the fewest ordinary words in it.
const (
	minCopyWords    = 5
	minCopyOrdinary = 3
)

var wordRE = regexp.MustCompile(`[A-Za-z]+(?:'[A-Za-z]+)?`)

// stopWords are left out when matching a bullet's words, and don't count as
// ordinary words in a copied run.
var stopWords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a an and are as at be been but by for from had has have he her his in into is it
		its of on or she that the their them then there these they this to was were which who with would you your`) {
		stopWords[w] = true
	}
}

// slideText is what a learner reads on a slide: its text, and each bullet's.
type slideText struct {
	all      string
	bullets  []string
	headings []string
}

// readSlide collects a slide's visible text. Speaker notes, scripts and
// styles aren't shown, so they're left out.
func readSlide(h []byte) slideText {
	root, err := html.Parse(bytes.NewReader(h))
	if err != nil {
		// html.Parse fails only when its reader does, and a bytes.Reader
		// never fails.
		panic(fmt.Sprintf("narration: parse slide HTML: %v", err))
	}
	var st slideText
	var all strings.Builder
	var walk func(n *html.Node, li *strings.Builder)
	walk = func(n *html.Node, li *strings.Builder) {
		if n.Type == html.ElementNode {
			if t := attr(n, "data-title"); t != "" {
				st.headings = append(st.headings, t)
			}
			if isHeading(n) {
				st.headings = append(st.headings, strings.Join(strings.Fields(nodeText(n)), " "))
			}
			switch n.DataAtom {
			case atom.Script, atom.Style, atom.Template, atom.Aside:
				return
			case atom.Li:
				var b strings.Builder
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, &b)
				}
				st.bullets = append(st.bullets, strings.Join(strings.Fields(b.String()), " "))
				return
			}
		}
		if n.Type == html.TextNode {
			all.WriteString(n.Data)
			all.WriteByte(' ')
			if li != nil {
				li.WriteString(n.Data)
				li.WriteByte(' ')
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, li)
		}
	}
	walk(root, nil)
	for _, b := range st.bullets {
		all.WriteString(b)
		all.WriteByte(' ')
	}
	st.all = all.String()
	return st
}

// checkSlide runs the slide rules on one slide.
func checkSlide(sl deck.Slide, o Options) []Finding {
	text := strings.TrimSpace(sl.Narration)
	if text == "" || len(sl.HTML) == 0 || (!o.enabled(SlideCopy) && !o.enabled(SlideBullets) && !o.enabled(SlideHeading)) {
		return nil
	}
	st := readSlide(sl.HTML)
	var fs []Finding
	if o.enabled(SlideCopy) {
		for _, run := range copiedRuns(text, st.all) {
			fs = append(fs, Finding{Rule: SlideCopy, Slide: sl.ID,
				Message: fmt.Sprintf("repeats the slide word for word: %q", run),
				Fix:     "tell the story the slide summarizes in your own words; keep word for word only terms a quiz tests"})
		}
	}
	if o.enabled(SlideHeading) {
		for _, s := range Sentences(text) {
			if h := spokenHeading(s, st.headings); h != "" {
				fs = append(fs, Finding{Rule: SlideHeading, Slide: sl.ID, Sentence: s,
					Message: fmt.Sprintf("speaks the slide's heading %q as a fragment", h),
					Fix:     "start with the story instead: the learner reads the heading, so say what it's about in a full sentence"})
			}
		}
	}
	if o.enabled(SlideBullets) && len(st.bullets) >= 2 && inOrder(text, st.bullets) {
		fs = append(fs, Finding{Rule: SlideBullets, Slide: sl.ID,
			Message: fmt.Sprintf("covers all %d bullets in the slide's order", len(st.bullets)),
			Fix:     "join the points with because, so, but or then, or tell them in the order a listener needs"})
	}
	return fs
}

// copiedRuns returns the maximal runs of words narration shares with the
// slide, longest first, keeping runs of minCopyWords or more with at least
// minCopyOrdinary ordinary words.
func copiedRuns(narration, slide string) []string {
	a := wordRE.FindAllString(narration, -1)
	b := wordRE.FindAllString(slide, -1)
	for i := range b {
		b[i] = strings.ToLower(b[i])
	}
	prev := make([]int, len(b)+1)
	runEnding := make([]int, len(a)+1) // longest shared run ending at a[i-1]
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		w := strings.ToLower(a[i-1])
		for j := 1; j <= len(b); j++ {
			if w == b[j-1] {
				cur[j] = prev[j-1] + 1
				runEnding[i] = max(runEnding[i], cur[j])
			}
		}
		prev = cur
	}
	var runs []string
	for end := 1; end <= len(a); end++ {
		n := runEnding[end]
		if n < minCopyWords || (end < len(a) && runEnding[end+1] == n+1) {
			continue // too short, or the next word extends it
		}
		run := a[end-n : end]
		ordinary := 0
		for _, w := range run {
			if unicode.IsLower(rune(w[0])) && !stopWords[strings.ToLower(w)] {
				ordinary++
			}
		}
		if ordinary >= minCopyOrdinary {
			if s := strings.Join(run, " "); !slices.Contains(runs, s) {
				runs = append(runs, s)
			}
		}
	}
	slices.SortStableFunc(runs, func(x, y string) int { return len(strings.Fields(y)) - len(strings.Fields(x)) })
	return runs
}

// inOrder reports whether narration speaks every bullet, in order. Each
// bullet is looked for after where the one before it was found: it is spoken
// when at least half its key words appear there, and its place is where the
// first of them does.
func inOrder(narration string, bullets []string) bool {
	words := wordRE.FindAllString(strings.ToLower(narration), -1)
	last := -1
	for _, b := range bullets {
		var keys []string
		for _, w := range wordRE.FindAllString(strings.ToLower(b), -1) {
			if len(w) > 3 && !stopWords[w] {
				keys = append(keys, w)
			}
		}
		if len(keys) == 0 {
			return false
		}
		from := max(last, 0)
		first, hits := -1, 0
		for _, k := range keys {
			if i := slices.Index(words[from:], k); i >= 0 {
				hits++
				if first < 0 || from+i < first {
					first = from + i
				}
			}
		}
		if hits*2 < len(keys) {
			return false
		}
		last = first
	}
	return true
}

// isHeading reports an element the learner reads as a heading: h1 to h6, or
// an element with the class kicker.
func isHeading(n *html.Node) bool {
	switch n.DataAtom {
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		return true
	}
	return slices.Contains(strings.Fields(attr(n, "class")), "kicker")
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// nodeText is the text inside n.
func nodeText(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			b.WriteByte(' ')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// spokenHeading returns the heading a sentence speaks as a fragment: the
// sentence is the heading, or opens on it and a colon. Words are compared
// without case or punctuation. Headings of one word are left out, since
// one word alone isn't a fragment a listener notices.
func spokenHeading(sentence string, headings []string) string {
	words := func(s string) string { return strings.ToLower(strings.Join(wordRE.FindAllString(s, -1), " ")) }
	whole := words(sentence)
	head, _, colon := strings.Cut(sentence, ":")
	for _, h := range headings {
		hw := words(h)
		if len(strings.Fields(hw)) < 2 {
			continue
		}
		if whole == hw || (colon && words(head) == hw) {
			return h
		}
	}
	return ""
}
