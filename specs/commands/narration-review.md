---
name: narration-review
description: Check, review and fix a course's narration for the ear, then hand it over for listening
arguments: [path]
dependencies: [coursespec]
process:
  - Find the course directory and the decks to review from the path
  - Run coursespec narration --format json
  - Run narration-fact-checker and narration-ear-reviewer in parallel
  - If either reports NO-GO or there are rule findings, run narration-writer on the flagged slides
  - Repeat the checks and reviews, at most three rounds
  - Run coursespec validate
  - Report the changes, anything left on purpose, and the listening step
---

Review a course's narration so it sounds like a person talking and keeps its facts.

`path` is a course directory, a section directory, or a deck file. With a course directory every deck is reviewed.

## Steps

1. Run `coursespec narration --format json <course dir>` for the rule findings.
2. Run the `narration-fact-checker` and `narration-ear-reviewer` agents in parallel on the same decks.
3. Give every finding to the `narration-writer` agent, which rewrites only the flagged slides' `data-vo`.
4. Repeat steps 1 to 3 until the rules are clean and both reviewers report GO, or three rounds have run. After three,
   stop and report what's left for a person to decide.
5. Run `coursespec validate <course dir>` and fix any error the edits caused.
6. Report each changed slide, old and new, and remind the person to listen: `vac html review <deck>`, then record with
   `vac html video --require-review`.

Never commit. Leave the changes for a person to review.

## Usage

```
/course-narration:narration-review courses/my-course
/course-narration:narration-review courses/my-course/sections/02-history/deck/index.html
```
