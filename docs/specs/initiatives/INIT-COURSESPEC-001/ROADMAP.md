# ROADMAP — Course directory format and validator

**Initiative:** `INIT-COURSESPEC-001`
**Repository:** `github.com/academyosio/course-spec`

Specs: [PRD](PRD.md), [TRD](TRD.md), [PLAN](PLAN.md). Work items carry
stable IDs (`RMI-COURSESPEC-NNN`), are reviewed and executed by phase, and
commits implementing one carry the trailer `Refs: RMI-COURSESPEC-<NNN>`.

## Phase 1 — Format and Validator

**Theme:** A course directory loads into one value and is checked by one command.

- [x] `RMI-COURSESPEC-001` Go types for course, section, lesson, quiz, and published state, including languages, certificate, video publishing, and theme
- [x] `RMI-COURSESPEC-002` Course directory loader, several courses per repository, and a shared theme
  - Depends on: `RMI-COURSESPEC-001`
- [x] `RMI-COURSESPEC-003` HTML deck lesson discovery and content fingerprints, covering translated narration
- [x] `RMI-COURSESPEC-004` Generated, embedded, and linted JSON Schema
  - Depends on: `RMI-COURSESPEC-001`
- [x] `RMI-COURSESPEC-005` `coursespec validate` and `coursespec lessons` with text and JSON output, authoring warnings, and changed-since-published status
  - Depends on: `RMI-COURSESPEC-002`, `RMI-COURSESPEC-003`, `RMI-COURSESPEC-004`

## Phase 2 — Proven and Documented

**Theme:** A real course validates, and people and agents can learn the format from its docs.

- [ ] `RMI-COURSESPEC-006` Port a real multi-section course and fold every gap back into the spec
  - Depends on: `RMI-COURSESPEC-005`
- [ ] `RMI-COURSESPEC-007` Example course covering every source type and question type
  - Depends on: `RMI-COURSESPEC-005`
- [x] `RMI-COURSESPEC-008` MkDocs site: terms, layout, file reference, validation errors
- [x] `RMI-COURSESPEC-009` Guide for AI agents writing a course
- [x] `RMI-COURSESPEC-010` v0.1.0 release, with the AcademyOS import and course recording specified against it
  - Depends on: `RMI-COURSESPEC-005`, `RMI-COURSESPEC-008`

## Phase 3 — More Sources and Exports

**Theme:** Courses not made from HTML decks fit, and quizzes reach other platforms.

- [ ] `RMI-COURSESPEC-011` Marp deck source
- [ ] `RMI-COURSESPEC-012` Video file source
- [ ] `RMI-COURSESPEC-013` Published-state writer helpers for recording and platform tools
- [ ] `RMI-COURSESPEC-014` QTI export for quizzes
- [ ] `RMI-COURSESPEC-015` Course-level final exam
- [ ] `RMI-COURSESPEC-016` Program manifest grouping courses into learning paths with a program certificate
- [ ] `RMI-COURSESPEC-017` Practice quizzes: a quiz `practice` flag, so only other quizzes count toward `allQuizzes` certificates

## Phase 4 — Recorded Narration

**Theme:** A lesson's recorded narration travels with the course, and players know when it is out of date.

- [x] `RMI-COURSESPEC-020` `recordings/recordings.json` beside a deck: types, reading and writing, and the JSON Schema
- [x] `RMI-COURSESPEC-021` Narration fingerprints and `CheckRecording`: current, stale or missing, with the stale slides
  - Depends on: `RMI-COURSESPEC-020`
- [x] `RMI-COURSESPEC-022` Load, validate and report recordings: paths, timings, languages, and each lesson's status
  - Depends on: `RMI-COURSESPEC-021`

## Phase 5 — Narration Quality

**Theme:** Narration sounds like a person talking, and every course is checked the same way before it is recorded.

- [x] `RMI-COURSESPEC-023` Narration style guide: rules for writing for the ear, and the review process, linked from the decks and AI agents guides
- [x] `RMI-COURSESPEC-024` `narration` package: deterministic style checks on each slide's narration, each finding with a rule, the sentence, and a fix
- [x] `RMI-COURSESPEC-025` `coursespec narration <dir>`: text and JSON output, rule selection and thresholds, and a non-zero exit with `--fail`
  - Depends on: `RMI-COURSESPEC-024`
- [x] `RMI-COURSESPEC-026` Narration agent team in the multi-agent-spec format: a writer, a fact checker and an ear reviewer, a VEAL loop gated on the deterministic checks, a command, and a skill; maintained in agent-team-course
  - Depends on: `RMI-COURSESPEC-023`, `RMI-COURSESPEC-025`
- [x] `RMI-COURSESPEC-027` Claude Code plugin generated from the team's specs with assistantkit; generated in agent-team-course
  - Depends on: `RMI-COURSESPEC-026`

## Phase 6 — Narration Cues

**Theme:** On a list slide, the item being spoken is emphasised as it is spoken, in the recording and in the player alike, so the learner never has to search the slide for it.

- [ ] `RMI-COURSESPEC-028` Cue directives: `[CUE:name]` in narration marks where the item with `data-cue="name"` becomes current, and `[CUE]` clears it; the deck package strips cues from the spoken text, as it does `[PAUSE:ms]`, and reports each cue's place in the narration
- [ ] `RMI-COURSESPEC-029` Cue validation: each cue names a `data-cue` element on its own slide, names are unique within a slide, and cues appear in narration order; fingerprints ignore cues, so adding them leaves a recording current only if the words are unchanged
  - Depends on: `RMI-COURSESPEC-028`
- [ ] `RMI-COURSESPEC-030` Cue narration rules: `long-cue` reports an item spoken over for more than about 60 words, where learners stop looking at the slide; `uncued-list`, off by default, reports a slide whose narration walks its bullets in order without cues
  - Depends on: `RMI-COURSESPEC-028`
- [ ] `RMI-COURSESPEC-031` Cue timing in recordings: `recordings.json` gives each cue's start time on its slide, from the voice's word timings, so a player of recorded narration emphasises items on time
  - Depends on: `RMI-COURSESPEC-028`, `RMI-COURSESPEC-020`
- [ ] `RMI-COURSESPEC-032` Cue presentation contract and guide: the current item gets the class `cue-current` and its siblings `cue-other`; emphasis, never reveal; reduced motion honoured; when to cue, in the narration style guide and the decks guide
  - Depends on: `RMI-COURSESPEC-028`
