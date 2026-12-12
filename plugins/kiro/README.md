# course-narration - Kiro CLI Plugin

Agent team that reviews and rewrites course narration for the ear, without changing its facts

## Agents

| Agent | Description |
|-------|-------------|
| `narration-ear-reviewer` | Read course narration as a listener would and report what still sounds written; read-only |
| `narration-fact-checker` | Check that course narration says only what its source says, with hedges and quiz wording intact; read-only |
| `narration-writer` | Rewrite course narration for the ear, following the narration style guide, without adding or changing facts |

## Usage

Run an agent with the Kiro CLI:

```bash
kiro-cli chat --agent narration-ear-reviewer "<your prompt>"
```

## Steering Files

Copy steering files to `.kiro/steering/` for automatic context loading:

```bash
mkdir -p .kiro/steering
cp steering/*.md .kiro/steering/
```

## Installation

Copy agents to your Kiro agents directory:

```bash
mkdir -p ~/.kiro/agents
cp agents/*.json ~/.kiro/agents/
```
