package version

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"gitlab.wikimedia.org/repos/releng/cli/internal/cli"
)

func TestVersionOutputGitMetadata(t *testing.T) {
	previousDetails, previousVerbosity := cli.VersionDetails, cli.Opts.Verbosity
	t.Cleanup(func() {
		cli.VersionDetails = previousDetails
		cli.Opts.Verbosity = previousVerbosity
	})
	cli.VersionDetails = cli.VersionAttributes{
		Version: "0.38.1", BuildDate: "2026-12-13T08:44:10Z",
		GitCommit: "abc1234", GitBranch: "main", GitState: "clean", GitSummary: "v0.38.1-gabc1234",
	}
	for _, format := range []string{"json", "jq", "pretty", "table"} {
		for _, verbosity := range []int{0, 1, 2} {
			t.Run(fmt.Sprintf("%s/verbosity=%d", format, verbosity), func(t *testing.T) {
				cli.Opts.Verbosity = verbosity
				cmd := Cmd()
				var out bytes.Buffer
				cmd.SetOut(&out)
				args := []string{"--output", format}
				if format == "jq" {
					args = append(args, "--format", "keys")
				}
				cmd.SetArgs(args)
				if err := cmd.Execute(); err != nil {
					t.Fatal(err)
				}
				got := out.String()
				base := "Version"
				git := []string{"GitCommit", "GitBranch", "GitState", "GitSummary"}
				if format == "json" || format == "jq" {
					base = `"version"`
					git = []string{`"git_commit"`, `"git_branch"`, `"git_state"`, `"git_summary"`}
				}
				if !strings.Contains(got, base) {
					t.Fatalf("missing version in %q", got)
				}
				for _, field := range git {
					if strings.Contains(got, field) != (verbosity >= 2) {
						t.Errorf("unexpected presence of %s in %q", field, got)
					}
				}
				if verbosity >= 2 && format != "jq" && !strings.Contains(got, "abc1234") {
					t.Errorf("missing commit value in %q", got)
				}
			})
		}
	}
}
