package main

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	coursespec "github.com/academyosio/course-spec"
	"github.com/academyosio/course-spec/narration"
)

// errNarration is returned with --fail when there are narration findings.
var errNarration = errors.New("the narration has findings")

type deckNarration struct {
	Section  string              `json:"section"`
	Deck     string              `json:"deck"`
	Findings []narration.Finding `json:"findings"`
}

type courseNarration struct {
	Dir      string          `json:"dir"`
	Findings int             `json:"findings"`
	Decks    []deckNarration `json:"decks"`
}

func newNarrationCommand() *cobra.Command {
	var format string
	var fail bool
	var opts narration.Options
	cmd := &cobra.Command{
		Use:   "narration <dir>",
		Short: "Check narration style: what a listener can't follow or a voice reads badly",
		Long: "Check each slide's default-language narration against the rules in\n" +
			"docs/guides/narration-style.md that a program can judge. Findings are\n" +
			"warnings; with --fail the command exits non-zero when there are any.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkFormat(format); err != nil {
				return report(cmd, err)
			}
			if err := opts.Validate(); err != nil {
				return report(cmd, err)
			}
			dirs, err := courseDirs(args[0])
			if err != nil {
				return report(cmd, err)
			}
			var results []courseNarration
			total := 0
			for _, d := range dirs {
				r, err := checkCourseNarration(d, opts)
				if err != nil {
					return report(cmd, err)
				}
				total += r.Findings
				results = append(results, r)
			}
			out := cmd.OutOrStdout()
			if format == "json" {
				if err := writeJSON(out, map[string]any{"courses": results}); err != nil {
					return err
				}
			} else {
				for _, r := range results {
					for _, dn := range r.Decks {
						for _, f := range dn.Findings {
							if _, err := fmt.Fprintf(out, "%s %s\n", dn.Deck, f.String()); err != nil {
								return err
							}
						}
					}
					if _, err := fmt.Fprintf(out, "%s: %d narration findings\n", r.Dir, r.Findings); err != nil {
						return err
					}
				}
			}
			if fail && total > 0 {
				return errNarration
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&format, "format", "text", "output format: text or json")
	cmd.Flags().BoolVar(&fail, "fail", false, "exit non-zero when there are findings")
	cmd.Flags().IntVar(&opts.MaxWords, "max-words", narration.DefaultMaxWords, "longest sentence, in words")
	cmd.Flags().IntVar(&opts.MaxSlideWords, "max-slide-words", narration.DefaultMaxSlideWords, "longest slide narration, in words")
	cmd.Flags().StringSliceVar(&opts.Rules, "rules", nil, "add rules that are off by default, such as digits")
	cmd.Flags().StringSliceVar(&opts.Skip, "skip", nil, "rules to leave out")
	return cmd
}

func checkCourseNarration(dir string, opts narration.Options) (courseNarration, error) {
	r := courseNarration{Dir: dir, Decks: []deckNarration{}}
	c, err := coursespec.Load(dir)
	if err != nil {
		return r, fmt.Errorf("%w\nrun coursespec validate %s for every problem and its fix", err, dir)
	}
	for _, s := range c.Sections {
		if s.Deck == nil {
			continue
		}
		fs := narration.CheckDeck(s.Deck, opts)
		if fs == nil {
			fs = []narration.Finding{}
		}
		deckFile := s.ID()
		if s.Manifest != nil && s.Manifest.Source.Path != "" {
			rel, err := filepath.Rel(dir, filepath.Join(s.Dir, s.Manifest.Source.Path))
			if err != nil {
				return r, err
			}
			deckFile = filepath.ToSlash(rel)
		}
		r.Findings += len(fs)
		r.Decks = append(r.Decks, deckNarration{Section: s.ID(), Deck: deckFile, Findings: fs})
	}
	return r, nil
}
