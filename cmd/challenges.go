package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/nightails/codeperminute/internal/challenge"
	"github.com/spf13/cobra"
)

var challengesListFlags struct {
	lang       string
	difficulty string
	category   string
	asJSON     bool
}

var challengesCmd = &cobra.Command{
	Use:   "challenges",
	Short: "Browse available challenges",
}

var challengesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available challenges",
	Args:  usageArgs(cobra.NoArgs),
	RunE:  runChallengesList,
}

var challengesShowCmd = &cobra.Command{
	Use:   "show <id>",
	Short: "Show a challenge without starting a session",
	Args:  usageArgs(cobra.ExactArgs(1)),
	RunE:  runChallengesShow,
}

func init() {
	flags := challengesListCmd.Flags()
	flags.StringVar(&challengesListFlags.lang, "lang", "", "filter by language")
	flags.StringVar(&challengesListFlags.difficulty, "difficulty", "", "filter by difficulty (easy, medium, hard)")
	flags.StringVar(&challengesListFlags.category, "category", "", "filter by category")
	flags.BoolVar(&challengesListFlags.asJSON, "json", false, "output as JSON")

	challengesCmd.AddCommand(challengesListCmd, challengesShowCmd)
}

func runChallengesList(cmd *cobra.Command, _ []string) error {
	var filter challenge.Filter
	filter.Language = challengesListFlags.lang

	if challengesListFlags.difficulty != "" {
		difficulty, err := challenge.ParseDifficulty(challengesListFlags.difficulty)
		if err != nil {
			return &usageError{fmt.Errorf("challenges list: %w", err)}
		}
		filter.Difficulty = difficulty
	}

	if challengesListFlags.category != "" {
		if !challenge.IsValidCategory(challengesListFlags.category) {
			return &usageError{fmt.Errorf("challenges list: unknown category %q", challengesListFlags.category)}
		}
		filter.Category = challengesListFlags.category
	}

	list := catalog.Filter(filter)
	out := cmd.OutOrStdout()

	if challengesListFlags.asJSON {
		data, err := json.MarshalIndent(list, "", "  ")
		if err != nil {
			return fmt.Errorf("challenges list: %w", err)
		}
		if _, err := out.Write(append(data, '\n')); err != nil {
			return err
		}
		return nil
	}

	return writeChallengeTable(out, list)
}

func writeChallengeTable(out io.Writer, list []challenge.Challenge) error {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, "ID\tLANGUAGE\tCATEGORY\tDIFFICULTY\tTITLE"); err != nil {
		return err
	}
	for _, ch := range list {
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			ch.ID, ch.Language, ch.Category, ch.Difficulty, ch.Title); err != nil {
			return err
		}
	}
	return w.Flush()
}

func runChallengesShow(cmd *cobra.Command, args []string) error {
	ch, ok := catalog.Get(args[0])
	if !ok {
		return fmt.Errorf("challenges show: challenge %q not found", args[0])
	}

	out := cmd.OutOrStdout()
	if _, err := fmt.Fprintf(out, "%s\nID: %s\nLanguage: %s\nCategory: %s\nDifficulty: %s\n\n%s",
		ch.Title, ch.ID, ch.Language, ch.Category, ch.Difficulty, ch.Text); err != nil {
		return err
	}
	if !strings.HasSuffix(ch.Text, "\n") {
		if _, err := fmt.Fprintln(out); err != nil {
			return err
		}
	}
	return nil
}
