package coursespec

// Pronunciations maps a term to how narration says it, per language:
// {"PostgreSQL": {"en-US": "post gres Q L"}}.
type Pronunciations map[string]map[string]string
