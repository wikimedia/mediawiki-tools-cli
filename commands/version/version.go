package version

import (
	"fmt"

	"github.com/spf13/cobra"
	"gitlab.wikimedia.org/repos/releng/cli/internal/cli"
	"gitlab.wikimedia.org/repos/releng/cli/internal/util/browser"
	cobrautil "gitlab.wikimedia.org/repos/releng/cli/internal/util/cobra"
	"gitlab.wikimedia.org/repos/releng/cli/internal/util/output"
)

type gitVersionInfo struct {
	GitCommit  string `json:"git_commit"`
	GitBranch  string `json:"git_branch"`
	GitState   string `json:"git_state"`
	GitSummary string `json:"git_summary"`
}

type versionInfo struct {
	BuildDate string `json:"build_date"`
	Version   string `json:"version"`
	Releases  string `json:"releases"`
	*gitVersionInfo
}

func (info versionInfo) fields() [][2]string {
	fields := [][2]string{
		{"BuildDate", info.BuildDate},
		{"Version", info.Version},
		{"Releases", info.Releases},
	}
	if info.gitVersionInfo != nil {
		fields = append(fields,
			[2]string{"GitCommit", info.GitCommit},
			[2]string{"GitBranch", info.GitBranch},
			[2]string{"GitState", info.GitState},
			[2]string{"GitSummary", info.GitSummary},
		)
	}
	return fields
}

func Cmd() *cobra.Command {
	out := output.Output{}
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Output the version information",
		Long:  "Output the version information. Use -vv to include Git build metadata.",
		Example: cobrautil.NormalizeExample(`version
version --output=json
version --output=jq --format='.version'
version -vv`),
		RunE: func(cmd *cobra.Command, args []string) error {
			if output.Type(out.Type) == output.WebType {
				if cli.VersionDetails.Version == "latest" {
					cmd.Println("You are using a 'latest' which indicates you built this yourself!")
					return nil
				}
				url := cli.VersionDetails.Version.ReleasePage()
				cmd.Println("Opening", url)
				browser.OpenURL(url)
				return nil
			}

			info := versionInfo{
				BuildDate: cli.VersionDetails.BuildDate,
				Version:   cli.VersionDetails.Version.String(),
				Releases:  "https://gitlab.wikimedia.org/repos/releng/cli/-/releases",
			}
			if cli.Opts.Verbosity > 1 {
				info.gitVersionInfo = &gitVersionInfo{
					GitCommit:  cli.VersionDetails.GitCommit,
					GitBranch:  cli.VersionDetails.GitBranch,
					GitState:   cli.VersionDetails.GitState,
					GitSummary: cli.VersionDetails.GitSummary,
				}
			}

			return out.Print(cmd, info)
		},
	}

	out.AddFlagsWithOpts(
		cmd,
		output.WithDefaultTTY(output.PrettyType),
		output.WithDefaultPipe(output.JSONType),
		output.WithAdditionalTypes(output.WebType),
		output.WithFilterFlagDisabled(),
		output.WithTableBinding(&output.TableBinding{
			Headings: []string{"Version Information", "Value"},
			ProcessObjects: func(object interface{}, table *output.Table) {
				if info, ok := object.(versionInfo); ok {
					for _, field := range info.fields() {
						table.AddRowS(field[0], field[1])
					}
				}
			},
		}),
		output.WithPrettyBinding(func(object interface{}, pretty *output.Pretty) {
			if info, ok := object.(versionInfo); ok {
				for _, field := range info.fields() {
					pretty.AddItem("Version Information", fmt.Sprintf("%s: %s", field[0], field[1]))
				}
			}
		}),
	)

	return cmd
}
