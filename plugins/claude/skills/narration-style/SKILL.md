---
name: narration-style
description: Rules for writing and reviewing course narration for the ear, without changing its facts
triggers: [narration, voiceover, data-vo, transcript, sounds human, sounds written, tts script]
dependencies: [coursespec]
---

# Narration Style

Rules for writing and reviewing course narration for the ear, without changing its facts

## Instructions

# Narration Style

Narration is each slide's `data-vo` in a course-spec deck. It is heard once, at speaking pace, by someone who can't see
punctuation or reread. The full guide, with examples, is
`docs/guides/narration-style.md` in github.com/academyosio/course-spec.

## Run the checks first

```bash
coursespec narration --format json <course dir>
```

Each finding has `rule`, `slide` (the data-id), `sentence` and `fix`. Fix them all unless a finding is deliberate.

## The rules

1. Say it the way a person would. If you wouldn't say it across a table, rewrite it.
2. One idea per sentence: mostly 8 to 20 words, never over 25.
3. No semicolons, parentheses or slashes. A colon only before a short payoff, never before a list.
4. Attribute up front: "Heritage counts four", not "four, according to Heritage" or "with its source".
5. Show the method, don't describe it. Explain how the course handles facts once, in the welcome.
6. Use contractions.
7. Full name once, then a short name. Drop middle initials when spoken.
8. At most three items in a spoken list, never buried mid-sentence.
9. Signpost like a speaker: "Now for the copies." One per lesson is plenty.
10. Don't read the slide. The slide shows figures and names; narration tells the story around them.
11. Write numbers and symbols the way they're said when a voice might misread them: "P C G S", "fifty percent",
    "eighteen oh four". Prices and counts stay exact.
12. Never add a fact, opinion or description the source doesn't hold. Wording may change; facts may not.
13. Keep hedges and attributions at the same strength: probably, likely, said to, by tradition, suspect, suggests.
14. Keep wording a quiz tests exactly as the quiz uses it.
15. Drop only what the slide shows and no quiz asks.

## The source

The course's source of facts is its article, report or research notes when it has them (look for `articles/`,
`research/` or a `COURSE.md` that names them), otherwise the slide itself. Quiz files are in each section's
`quiz.json`. Check narration against both.

## What a listener notices

- A sentence that makes you hold the subject while a clause goes by.
- Words from writing: "the former", "the latter", "respectively", "as follows", "the course leaves it open".
- Three sentences in a row with the same shape or opener.
- A slide that repeats, word for word, what's on screen.
- Abstract nouns doing the work of verbs: "the determination of the date" instead of "dating it".

