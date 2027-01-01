# Writing Narration

Narration, each slide's `data-vo`, is heard once, at speaking pace, by someone who can't see punctuation or reread a
sentence. Write it the way a good teacher would say it, not the way an article reads. Whatever the course uses as its
source of facts, an article, a report, or the slides themselves, stays the source of what is said. Narration changes
only how it's said.

Every course is checked the same way: deterministic rules first (`coursespec narration`), then agents for what rules
can't judge, then a person listening. See [Review process](#review-process).

## Rules

1. **Say it the way a person would.** Read it aloud. If you wouldn't say it to someone across a table, rewrite it.
   "Where sources disagree, you will hear each one, with its source" reads like a rulebook; "When the sources disagree,
   we'll tell you who says what" sounds like a teacher.
2. **One idea per sentence.** Most sentences run 8 to 20 words. Split any over 25, and any that needs a breath in the
   middle.
3. **No punctuation the ear can't hear.** No semicolons, parentheses or slashes. Use a colon only before a short payoff
   ("Here's the twist: none were struck that year"), never before a list or a second clause.
4. **Attribute up front, in plain words.** "Heritage counts four" or "The museum says 1857", not "four, according to
   the dealer's roster" or "with its source" at the end of a sentence.
5. **Show the method, don't describe it.** Say once, in the welcome, how the course handles facts. After that, give
   both sides of a dispute without announcing that you're doing so.
6. **Contractions are welcome.** It's, didn't, that's, we'll.
7. **Short names after the first mention.** Give the full name on the slide and a natural one in the narration ("a
   collector named Matthew Stickney"), then "Stickney". Don't speak initials, leading or middle: "Loudon Snowden",
   not "A. Loudon Snowden", and "Jacob Eckfeldt", not "Jacob B. Eckfeldt". Keep one only when two people would
   otherwise be confused. The slide can show the full name. Spell out titles and other abbreviations: "Doctor
   Charles Spiers", not "Dr. Charles Spiers", and "Mister", "Saint", "Company" and "versus" for "Mr.", "St.",
   "Co." and "vs.". A voice may read an abbreviation as written.
8. **No more than three items in a spoken list,** and none buried mid-sentence. Break longer lists into sentences.
9. **Signpost like a speaker.** "Let's start with the puzzle in the name." "Now for the copies." "So how do you tell
   them apart?" One signpost per lesson is plenty. A signpost is a whole sentence. A bare question of a few words
   between statements ("Who did it?") sounds like a heading read aloud: fold it into its answer ("As for who did it,
   P C G S names Theodore Eckfeldt").
10. **Don't read the slide.** The slide shows the dates, figures and names. The narration tells the story around them.
    Narration reads the slide when it recites the bullets in the slide's order and words with nothing joining them,
    speaks the kicker, heading or title as a fragment or opens on it ("Eighteen fifty-eight: the first cable."),
    lesson cards included, speaks the slide's
    shorthand (verbless items, initials, dates the listener doesn't need), never points to the picture that carries
    the point, or ends on a list item instead of a payoff, a question or a bridge to the next slide. Point to the
    picture when it carries the point, not on every slide.
11. **Write numbers and symbols the way they should be said,** when the voice might misread them: "P C G S", "fifty
    percent", "eighteen oh four" for a year, "HK ten thirty-one" for a catalog number. Keep the written form on the
    slide. Prices and counts stay exact.
12. **Don't add facts.** A rewrite may reorder, split, shorten or rephrase. It may not add a fact, an opinion or a
    description the source doesn't support. If the better sentence needs a new fact, put it in the source first. If
    the narration drops something for good, drop it from the source too, so the source stays the source.
13. **Keep hedges and attributions at the same strength.** Probably, likely, said to, by tradition, suspect, holds,
    suggests. A rewrite must not firm them up ("suspect" is not "culprit") or drop them.
14. **Keep diagnostic and quiz-tested wording exact.** If a quiz asks about "lettered after striking" or a letter sitting
    "entirely above" a cloud, the narration says exactly that. "Right above" is not "entirely above" to a listener.
15. **Drop only what the slide shows and no quiz asks.** Narration may leave out a day or a lot number that's on the
    slide, but never a detail a quiz question depends on.

## Before and after

> **Before:** "Every fact in this course comes with its source. Where sources disagree, you will hear each one, with
> its source. Counts come with the date they are from. And where the record does not answer a question, the course
> leaves it open."
>
> **After:** "A word on how we handle facts. You'll always hear where a fact comes from. When the sources disagree,
> we'll tell you who says what. Counts are as of December twenty twenty-six. And when nobody knows the answer, we'll say
> so."

## Review process

Each slide's narration passes five checks before it's recorded.

1. **Rules.** `coursespec narration <dir>` finds overlong sentences and slides, punctuation the ear can't hear, buried
   lists, symbols, phrases from writing, and spoken initials. Fix every finding, or leave it on purpose.
2. **Fact check.** The `narration-fact-checker` agent, or a second person, compares the narration with its source and
   confirms that only the wording changed: nothing added, no quiz-tested detail dropped, no hedge firmed up.
3. **Ear review.** The `narration-ear-reviewer` agent reads each lesson as a listener would, without the slides, and
   flags what still sounds written.
4. **Slide review.** The `narration-slide-reviewer` agent reads each slide's narration with the slide in view and flags
   narration that reads the slide aloud instead of talking to it.
5. **Listening.** A person plays each slide in the recording tool's review page (`vac html review`) and approves it,
   or requests changes with a note starting `ear:` for stilted wording or `name:` for a mispronounced name. Record with
   `vac html video --require-review`, so nothing unapproved is recorded.

Steps 1 to 4 run together as the `narration-fix` loop in
[agent-team-course](https://github.com/academyosio/agent-team-course): the rules and the three reviewers validate, the
`narration-writer` fixes what they find, and after three attempts the loop hands over to a person. In Claude Code,
install the team with `make install` in that repository and run `/narration-review <deck>`.

## Checks

```
coursespec narration <dir>                      every course in or beneath dir
coursespec narration <dir> --format json        for tools and agents
coursespec narration <dir> --fail               exit non-zero when there are findings
coursespec narration <dir> --max-words 20       a stricter sentence limit
coursespec narration <dir> --rules digits       add rules that are off by default
coursespec narration <dir> --skip symbol        leave out a rule
```

| Rule | Finds |
|---|---|
| `long-sentence` | a sentence over 25 words (`--max-words`) |
| `long-slide` | a slide's narration over 170 words (`--max-slide-words`) |
| `unspoken-punctuation` | `;` `(` `)` `[` `]` `/` `→` |
| `colon-list` | a colon followed by a list of three or more |
| `long-list` | four or more items in one sentence |
| `symbol` | `$` `%` `&` `#` `@` `+` `=` `<` `>` |
| `written-phrase` | "the former", "the latter", "respectively", "as follows", "see below", "e.g.", "i.e.", "etc." |
| `abbreviation` | a title or other abbreviation a voice may read as written: "Dr.", "Mr.", "Mrs.", "St.", "Jr.", "Gen.", "Co.", "vs." (rule 7) |
| `repeated-opener` | three sentences in a row starting with the same word |
| `initial` | an initial spoken in a name, leading or middle: "A. Loudon Snowden", "Jacob B. Eckfeldt", "R A McClure" (rule 7) |
| `short-question` | a question of four words or fewer as its own sentence, such as "Who did it?" (rule 9) |
| `slide-heading` | a sentence that is only one of the slide's headings, its kicker or its title, or opens on one and a colon (rule 10) |
| `slide-copy` | a run of five or more words repeated from the slide, at least three of them ordinary words, so a shared name alone isn't one (rule 10) |
| `slide-bullets` | narration that covers every bullet, two or more, in the slide's order (rule 10); off by default, since a story told in time order can do that and still sound natural |
| `digits` | digits, which voices read inconsistently; off by default |

Narration findings are warnings. They never make a course invalid, so `coursespec validate` doesn't report them.
