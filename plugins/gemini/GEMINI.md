# Course Narration Team

Reviews each slide's narration (data-vo) in a course-spec deck so it sounds like a person talking and keeps its facts.

## Command

- `/course-narration:narration-review <deck or course dir>` - check, review and fix narration, then hand over for listening

## Agents

- narration-writer - rewrites narration for the ear without adding facts
- narration-fact-checker - compares narration with its source; read-only
- narration-ear-reviewer - flags what still sounds written; read-only

## Dependencies

- `coursespec` - deterministic narration checks (`coursespec narration`)
- `vac` - the listening review (`vac html review`), run by a person