package narration

import (
	"slices"
	"strings"
	"testing"

	"github.com/academyosio/course-spec/deck"
)

const keeperSlide = `<section class="slide" data-id="keeper" data-vo="%s">
  <p class="kicker">1858</p>
  <h2>The first keeper</h2>
  <ul>
    <li><strong>Ellen Marsh</strong> appointed keeper</li>
    <li>Log kept nightly, 1858 to 1891</li>
    <li>Which lamp came first? Sources disagree</li>
  </ul>
  <figure><img src="log.jpg" alt="The keeper's log"><figcaption>The keeper's log</figcaption></figure>
  <aside class="notes">Mention the storm of 1871 if there is time.</aside>
</section>`

func checkKeeper(t *testing.T, narration string, o Options) []Finding {
	t.Helper()
	d, err := deck.Parse(strings.NewReader(strings.Replace(keeperSlide, "%s", narration, 1)))
	if err != nil {
		t.Fatal(err)
	}
	return CheckDeck(d, o)
}

func TestSlideRules(t *testing.T) {
	tests := []struct {
		name      string
		narration string
		o         Options
		want      []string // rules expected, in any order
		notWant   []string
	}{
		{
			name:      "reads the slide",
			narration: "The first keeper. Ellen Marsh was appointed keeper. The log was kept nightly. Which lamp came first? Sources disagree.",
			o:         Options{Rules: []string{SlideBullets}},
			want:      []string{SlideCopy, SlideBullets},
		},
		{
			name:      "talks to the slide",
			narration: "The light's first keeper was Ellen Marsh. For thirty years she wrote in her log every night, and that's her log you see here. The sources don't agree on which lamp came first.",
			o:         Options{Rules: []string{SlideBullets}},
			notWant:   []string{SlideCopy},
		},
		{
			name:      "a shared name alone is not copying",
			narration: "Her name was Ellen Marsh, and she kept the light for the town.",
			notWant:   []string{SlideCopy},
		},
		{
			name:      "speaker notes are not slide text",
			narration: "Mention the storm of eighteen seventy-one, which nearly took the tower.",
			notWant:   []string{SlideCopy},
		},
		{
			name:      "bullets in order is off by default",
			narration: "Ellen Marsh was appointed keeper, and her log ran nightly for decades, though which lamp came first, the sources disagree.",
			notWant:   []string{SlideBullets},
		},
		{
			name:      "bullets out of order are not reported",
			narration: "Which lamp came first, the sources disagree. But Ellen Marsh's log ran nightly after she was appointed keeper.",
			o:         Options{Rules: []string{SlideBullets}},
			notWant:   []string{SlideBullets},
		},
		{
			name:      "skip turns the copy rule off",
			narration: "The first keeper. Ellen Marsh was appointed keeper. The log was kept nightly.",
			o:         Options{Skip: []string{SlideCopy}},
			notWant:   []string{SlideCopy},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rules(checkKeeper(t, tt.narration, tt.o))
			for _, r := range tt.want {
				if !slices.Contains(got, r) {
					t.Errorf("rules = %v, want %s", got, r)
				}
			}
			for _, r := range tt.notWant {
				if slices.Contains(got, r) {
					t.Errorf("rules = %v, don't want %s", got, r)
				}
			}
		})
	}
}

func TestCopiedRuns(t *testing.T) {
	runs := copiedRuns("He wrote that the log was kept nightly by the keeper.", "Log kept nightly. The log was kept nightly by the keeper of the light.")
	if !slices.Equal(runs, []string{"the log was kept nightly by the keeper"}) {
		t.Fatalf("copiedRuns = %q", runs)
	}
}

func TestSlideHeading(t *testing.T) {
	for _, tt := range []struct {
		narration string
		want      bool
	}{
		{"The first keeper. Ellen Marsh was appointed in eighteen fifty-eight.", true},
		{"The first keeper: Ellen Marsh, appointed in eighteen fifty-eight.", true},
		{"The light's first keeper was Ellen Marsh, appointed in eighteen fifty-eight.", false},
		// A one-word kicker alone isn't a fragment the rule reports.
		{"Eighteen fifty-eight. Ellen Marsh was appointed.", false},
	} {
		got := slices.Contains(rules(checkKeeper(t, tt.narration, Options{})), SlideHeading)
		if got != tt.want {
			t.Errorf("%q: slide-heading reported = %v, want %v", tt.narration, got, tt.want)
		}
	}
}

func TestSlideHeadingFromTitle(t *testing.T) {
	d, err := deck.Parse(strings.NewReader(`<section class="slide" data-id="next" data-title="What Comes Next" data-vo="What comes next. The final assessment."><h2>Up next</h2></section>`))
	if err != nil {
		t.Fatal(err)
	}
	if got := rules(CheckDeck(d, Options{})); !slices.Contains(got, SlideHeading) {
		t.Fatalf("rules = %v, want %s", got, SlideHeading)
	}
}
