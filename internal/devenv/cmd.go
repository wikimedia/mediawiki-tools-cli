package devenv

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"os"
	osexec "os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/moby/moby/client"
	"github.com/spf13/cobra"
	"gitlab.wikimedia.org/repos/releng/cli/internal/cli"
	"gitlab.wikimedia.org/repos/releng/cli/internal/exec"
	cobrautil "gitlab.wikimedia.org/repos/releng/cli/internal/util/cobra"
	"gitlab.wikimedia.org/repos/releng/cli/pkg/docker"
	"gitlab.wikimedia.org/repos/releng/cli/pkg/dockercompose"
)

type ServiceTexts struct {
	// Long description for the top level command
	Long string
	// Output after the service has been created
	OnCreate string
	// Additional containers to stop/remove with this service group, but never
	// start implicitly. For example, tunnels depend on the local web proxy.
	ShutdownServices []string
}

func NewServiceCmd(name string, texts ServiceTexts, aliases []string) *cobra.Command {
	return NewServiceCmdP(&name, texts, aliases)
}

/*NewServiceCmd a new command for a single service, such as mailhog.*/
func NewServiceCmdP(name *string, texts ServiceTexts, aliases []string) *cobra.Command {
	return NewServiceCmdDifferingNamesP(name, name, texts, aliases)
}

func NewServiceCmdDifferingNames(commandName string, serviceName string, texts ServiceTexts, aliases []string) *cobra.Command {
	return NewServiceCmdDifferingNamesP(&commandName, &serviceName, texts, aliases)
}

/*NewServiceCmdDifferingNames a new command for a single service, such as mailhog.*/
func NewServiceCmdDifferingNamesP(commandName *string, serviceName *string, texts ServiceTexts, aliases []string) *cobra.Command {
	dereferencedCommandName := *commandName
	cmd := &cobra.Command{
		Use:     *commandName,
		GroupID: "service",
		Short:   fmt.Sprintf("%s service", dereferencedCommandName),
		Aliases: aliases,
		RunE:    nil,
	}

	if len(texts.Long) > 0 {
		cmd.Long = cli.RenderMarkdown(texts.Long)
	}

	cmd.AddCommand(NewImageCmdP(serviceName))
	cmd.AddCommand(NewServiceCreateCmdP(serviceName, texts.OnCreate))
	cmd.AddCommand(NewServiceRebuildCmdP(serviceName, texts.OnCreate))
	cmd.AddCommand(NewServiceDestroyCmdP(serviceName, texts.ShutdownServices...))
	cmd.AddCommand(NewServiceStopCmdP(serviceName, texts.ShutdownServices...))
	cmd.AddCommand(NewServiceStartCmdP(serviceName))
	cmd.AddCommand(NewServiceExposeCmdP(serviceName))
	// There is an expectation that the main service for exec has the same name as the service command overall
	cmd.AddCommand(NewServiceExecCmdP(serviceName, serviceName))

	return cmd
}

/*NewServicesCmd a new command for a set of grouped services, such as various flavours of shellbox.*/
func NewServicesCmd(groupName string, texts ServiceTexts, aliases []string) *cobra.Command {
	cmd := &cobra.Command{
		Use:     groupName,
		GroupID: "service",
		Short:   fmt.Sprintf("%s services", groupName),
		Long:    cli.RenderMarkdown(texts.Long),
		Aliases: aliases,
		RunE:    nil,
	}
	cmd.AddGroup(&cobra.Group{
		ID:    "service",
		Title: "Service Commands",
	})
	return cmd
}

func NewServiceCreateCmd(name string, onCreateText string) *cobra.Command {
	return NewServiceCreateCmdP(&name, onCreateText)
}

func NewServiceCreateCmdP(name *string, onCreateText string) *cobra.Command {
	opts := &dockercompose.UpOptions{Detached: true}
	cmd := newServiceUpCmdP(name, onCreateText, opts)
	cmd.Flags().BoolVar(&opts.ForceRecreate, "force-recreate", false, "Force recreation of containers")
	cmd.Flags().BoolVar(&opts.Build, "build", false, "Build images before starting containers")
	return cmd
}

func NewServiceRebuildCmd(name string, onCreateText string) *cobra.Command {
	return NewServiceRebuildCmdP(&name, onCreateText)
}

func NewServiceRebuildCmdP(name *string, onCreateText string) *cobra.Command {
	cmd := newServiceUpCmdP(name, onCreateText, &dockercompose.UpOptions{
		Detached: true, Build: true, ForceRecreate: true,
	})
	cmd.Use = "rebuild"
	cmd.Short = "Build images and recreate the containers"
	cmd.Long = "Build images and recreate the service containers, preserving their volumes.\nEquivalent to create --build --force-recreate; Docker's build cache is reused."
	return cmd
}

func newServiceUpCmdP(name *string, onCreateText string, opts *dockercompose.UpOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create the containers",
		Long:  fmt.Sprintf("Start the %s service in the local development environment. Use --build to build its image first or --force-recreate to replace its containers.", *name),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedName := *name
			if err := DefaultForUser().PrepareGatewayWithOutput(cmd.ErrOrStderr()); err != nil {
				return err
			}
			file := DefaultForUser().DockerCompose().File(dereferencedName)
			contents, err := file.Contents()
			if err != nil {
				return err
			}
			services := contents.StartServiceNames(dereferencedName)
			if len(services) == 0 {
				return fmt.Errorf("no default services to start for %s", dereferencedName)
			}
			if err := DefaultForUser().DockerCompose().WithIO(cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()).Up(services, *opts); err != nil {
				return err
			}
			if len(onCreateText) > 0 {
				text := strings.ReplaceAll(onCreateText, "`wm dev ", "`"+cmd.Root().Name()+" dev ")
				fmt.Fprint(cmd.ErrOrStderr(), cli.RenderMarkdown(text))
			}
			return DefaultForUser().MergeRunningResumeServices()
		},
	}
	cmd.Annotations = map[string]string{"group": "Control"}
	return cmd
}

func NewServiceDestroyCmd(name string) *cobra.Command {
	return NewServiceDestroyCmdP(&name)
}

func NewServiceDestroyCmdP(name *string, additionalServices ...string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "destroy",
		Short: "Destroy the containers",
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedName := *name
			if err := DefaultForUser().EnsureReady(); err != nil {
				return err
			}
			file := DefaultForUser().DockerCompose().File(dereferencedName)
			contents, err := file.Contents()
			if err != nil {
				return err
			}
			services := contents.ServiceNames()
			services = append(services, additionalServices...)
			volumes := contents.VolumeNames()

			err = DefaultForUser().DockerCompose().WithIO(cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()).Rm(services, dockercompose.RmOptions{
				Stop:                   true,
				Force:                  true,
				RemoveAnonymousVolumes: true,
			})
			if err != nil {
				return err
			}
			if len(volumes) > 0 {
				err := DefaultForUser().DockerCompose().WithIO(cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()).VolumesRm(volumes)
				if err != nil {
					return err
				}
			}
			return DefaultForUser().UpdateResumeServices(services, false)
		},
	}
	cmd.Annotations = make(map[string]string)
	cmd.Annotations["group"] = "Control"
	return cmd
}

func NewServiceStopCmd(name string) *cobra.Command {
	return NewServiceStopCmdP(&name)
}

func NewServiceStopCmdP(name *string, additionalServices ...string) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "stop",
		Aliases: []string{"suspend"},
		Short:   "Stop the containers",
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedName := *name
			if err := DefaultForUser().EnsureReady(); err != nil {
				return err
			}
			file := DefaultForUser().DockerCompose().File(dereferencedName)
			contents, err := file.Contents()
			if err != nil {
				return err
			}
			services := contents.ServiceNames()
			services = append(services, additionalServices...)
			err = DefaultForUser().DockerCompose().WithIO(cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()).Stop(services)
			if err != nil {
				return err
			}
			return DefaultForUser().UpdateResumeServices(services, false)
		},
	}
	cmd.Annotations = make(map[string]string)
	cmd.Annotations["group"] = "Control"
	return cmd
}

func NewServiceStartCmd(name string) *cobra.Command {
	return NewServiceStartCmdP(&name)
}

func NewServiceStartCmdP(name *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "start",
		Aliases: []string{"resume"},
		Short:   "Start the containers",
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedName := *name
			if err := DefaultForUser().PrepareGatewayWithOutput(cmd.ErrOrStderr()); err != nil {
				return err
			}
			file := DefaultForUser().DockerCompose().File(dereferencedName)
			contents, err := file.Contents()
			if err != nil {
				return err
			}
			services := contents.StartServiceNames(dereferencedName)
			if len(services) == 0 {
				return fmt.Errorf("no default services to start for %s", dereferencedName)
			}
			err = DefaultForUser().DockerCompose().WithIO(cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()).Up(services, dockercompose.UpOptions{Detached: true})
			if err != nil {
				return err
			}
			return DefaultForUser().MergeRunningResumeServices()
		},
	}
	cmd.Annotations = make(map[string]string)
	cmd.Annotations["group"] = "Control"
	return cmd
}

// TODO move these commands into cmd/docker/genericservice ?
// TODO split each cmd into its own file
// TODO exreact the Examples, such as that below into own files

func NewServiceExecCmd(name string, service string) *cobra.Command {
	return NewServiceExecCmdP(&name, &service)
}

func NewServiceExecCmdP(name *string, service *string) *cobra.Command {
	var User string
	cmd := &cobra.Command{
		Use:     "exec [flags] [command...]",
		Example: cobrautil.NormalizeExample("exec bash\nexec -- bash --help\nexec --user root bash\nexec --user root -- bash --help"),
		Short:   "Execute a command in the main container",
		Long:    fmt.Sprintf("Run a command inside the %s container. Arguments after -- are passed to the container command; use --user to choose the execution user.", *service),
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedName := *name
			dereferencedService := *service
			if err := DefaultForUser().EnsureReady(); err != nil {
				return err
			}
			if err := DefaultForUser().DockerCompose().File(dereferencedName).RequireExists(); err != nil {
				return err
			}
			command, env := CommandAndEnvFromArgs(args)
			containerID, containerIDErr := DefaultForUser().DockerCompose().ContainerID(dereferencedService)
			if containerIDErr != nil {
				return containerIDErr
			}
			exitCode := docker.Exec(
				containerID,
				docker.ExecOptions{
					Command: command,
					Env:     env,
					User:    docker.ContainerUser(User),
				},
			)
			if exitCode != 0 {
				cmd.Root().Annotations = make(map[string]string)
				cmd.Root().Annotations["exitCode"] = strconv.Itoa(exitCode)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&User, "user", "u", "", docker.ContainerUserHelp)
	return cmd
}

func NewServiceExposeCmd(name string) *cobra.Command {
	return NewServiceExposeCmdP(&name)
}

//go:embed expose.long.md
var devExposeLong string

func NewServiceExposeCmdP(name *string) *cobra.Command {
	var externalPort string
	var internalPort string
	cmd := &cobra.Command{
		Use:    "expose",
		Hidden: true, // Hide as deprecated
		Short:  "DEPRECATED: Expose a port in a running container",
		Long:   cli.RenderMarkdown(devExposeLong),
		Example: cobrautil.NormalizeExample(`
		expose
		expose --external-port 1234
		expose --external-port 1234 --internal-port 80
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedName := *name
			m := DefaultForUser()
			if err := m.EnsureReady(); err != nil {
				return err
			}
			if err := m.DockerCompose().File(dereferencedName).RequireExists(); err != nil {
				return err
			}

			ctx := context.Background()
			cli, err := docker.NewClientFromEnv()
			if err != nil {
				return err
			}
			defer cli.Close()
			containerID, err := m.DockerCompose().ContainerID(dereferencedName)
			if err != nil {
				// unable to execute command, no container found for service: mysql
				if strings.Contains(err.Error(), "no container found") {
					return fmt.Errorf("Container must be running before you can expose a port")
				}
				return err
			}

			// Lookup internal port from an env var if not provided
			if internalPort == "" {
				slog.Debug("No internal port provided, looking up from container env")
				containerJson, err := cli.ContainerInspect(ctx, containerID, client.ContainerInspectOptions{})
				if err != nil {
					return fmt.Errorf("unable to inspect container: %w", err)
				}

				// Get the DEFAULT_EXPOSE_PORT environment variable from the containerJson if set
				for _, env := range containerJson.Container.Config.Env {
					if strings.HasPrefix(env, "DEFAULT_EXPOSE_PORT=") {
						internalPort = strings.Split(env, "=")[1]
					}
				}
				if internalPort == "" {
					return fmt.Errorf("No known default port to expose, please specify one with --internal-port")
				}
			}

			var publish string
			if externalPort == "" {
				// Random port will be chosen by docker
				publish = internalPort
			} else {
				publish = externalPort + ":" + internalPort
			}

			network := m.dockerNetworkName()

			return exec.RunTTYCommand(osexec.Command(
				"docker", "run",
				"--publish", publish,
				"--link", containerID,
				"--network", network,
				"alpine/socat:1.8.1.3",
				"tcp-listen:"+internalPort+",fork,reuseaddr", "tcp-connect:"+dereferencedName+":"+internalPort,
			)) // #nosec G204
		},
	}
	cmd.Flags().StringVarP(&externalPort, "external-port", "e", "", "External port to expose")
	cmd.Flags().StringVarP(&internalPort, "internal-port", "i", "", "Internal port to expose")
	return cmd
}

func NewServiceCommandCmd(service string, commands []string, aliases []string) *cobra.Command {
	return NewServiceCommandCmdP(&service, commands, aliases)
}

func NewServiceCommandCmdP(service *string, commands []string, aliases []string) *cobra.Command {
	return &cobra.Command{
		// Mention that additional flags will be passed on to the original command
		Use:     fmt.Sprintf("%s [flags] -- [%s flags]", commands[0], commands[0]),
		Aliases: aliases,
		Short:   fmt.Sprintf("Runs %s in the container", commands[0]),
		Long:    fmt.Sprintf("Run %s in the service container. Arguments after -- are passed directly to %s.", commands[0], commands[0]),
		Args:    cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedName := *service
			if err := DefaultForUser().EnsureReady(); err != nil {
				return err
			}
			userCommand, env := CommandAndEnvFromArgs(args)
			containerId, containerIDErr := DefaultForUser().DockerCompose().ContainerID(dereferencedName)
			if containerIDErr != nil {
				return containerIDErr
			}
			exitCode := docker.Exec(
				containerId,
				docker.ExecOptions{
					Command: append(commands, userCommand...),
					Env:     env,
				},
			)
			if exitCode != 0 {
				cmd.Root().Annotations = make(map[string]string)
				cmd.Root().Annotations["exitCode"] = strconv.Itoa(exitCode)
			}
			return nil
		},
		DisableFlagsInUseLine: true,
	}
}

type WherePathProvider func() string

func NewWhereCmd(description string, pathProvider WherePathProvider) *cobra.Command {
	return &cobra.Command{
		Use:   "where",
		Short: "Outputs the path of " + description,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), pathProvider())
			return err
		},
	}
}

func NewImageCmd(service string) *cobra.Command {
	return NewImageCmdP(&service)
}

func NewImageCmdP(service *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "image",
		Short: "Interact with the image used for the service",
	}

	get := &cobra.Command{
		Use:   "get",
		Short: "Outputs the name of the image currently being used",
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedService := *service
			if err := DefaultForUser().EnsureReady(); err != nil {
				return err
			}
			config, err := DefaultForUser().DockerCompose().Config()
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), config.Services[dereferencedService].Image)
			return err
		},
	}
	cmd.AddCommand(get)

	set := &cobra.Command{
		Use:   "set",
		Short: "Sets the image to use for the service as an overrides environment variable",
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedService := *service
			if err := DefaultForUser().EnsureReady(); err != nil {
				return err
			}
			if err := DefaultForUser().Env().Set(strings.ToUpper(strings.ReplaceAll(dereferencedService, "-", "_"))+"_IMAGE", args[0]); err != nil {
				return err
			}
			return nil
		},
	}
	cmd.AddCommand(set)

	reset := &cobra.Command{
		Use:   "reset",
		Args:  cobra.NoArgs,
		Short: "Resets the image to use for the service to the default image specified in the docker-compose.yml file",
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedService := *service
			if err := DefaultForUser().EnsureReady(); err != nil {
				return err
			}
			if err := DefaultForUser().Env().Delete(strings.ToUpper(strings.ReplaceAll(dereferencedService, "-", "_")) + "_IMAGE"); err != nil {
				return err
			}
			return nil
		},
	}
	cmd.AddCommand(reset)

	cmd.AddCommand(NewImageDockerfileCmdP(service))

	return cmd
}

func NewImageDockerfileCmd(service string) *cobra.Command {
	return NewImageDockerfileCmdP(&service)
}

// NewImageDockerfileCmdP returns the "image dockerfile" sub-command that lets users
// build a service image from a custom Dockerfile instead of pulling a pre-built one.
//
// Three options are available for how a service image is sourced:
//  1. Default   – no override; the image specified in the compose file is used.
//  2. Custom image (image set) – a pre-built image is pulled from a registry.
//  3. Custom Dockerfile (image dockerfile set) – an image is built locally from a
//     Dockerfile supplied by the user.
func NewImageDockerfileCmdP(service *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dockerfile",
		Short: "Build the service image from a custom Dockerfile",
		Long: `Build a service image from a custom Dockerfile. Use set to activate a file, edit to change it, and rebuild to apply changes.

Guide: mw help guides dev dockerfiles`,
		Example: cobrautil.NormalizeExample(`
dockerfile set
dockerfile set ./Dockerfile
dockerfile edit
# Run this service's rebuild command to build and apply the image.`),
	}

	set := &cobra.Command{
		Use:   "set [path]",
		Short: "Activate a custom Dockerfile for this service",
		Long: `Activate a custom Dockerfile for this service. Without a path, create or reuse Dockerfile.<service> in the environment directory. With a path, use that file; relative paths are resolved from the current directory.

The Dockerfile's directory is the build context. COPY sources must be inside it; use .dockerignore to exclude credentials and unrelated files.

Setting a file does not rebuild running containers. Run the service's rebuild command to build and apply it.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedService := *service
			if err := DefaultForUser().EnsureReady(); err != nil {
				return err
			}

			var dockerfilePath string
			if len(args) == 1 {
				// Use the caller-supplied path – it must already exist.
				var err error
				dockerfilePath, err = filepath.Abs(args[0])
				if err != nil {
					return fmt.Errorf("resolve Dockerfile path: %w", err)
				}
				if _, err := os.Stat(dockerfilePath); err != nil {
					return fmt.Errorf("cannot access dockerfile %s: %w", dockerfilePath, err)
				}
			} else {
				// Create (or reuse) a managed Dockerfile in the working directory.
				dockerfilePath = defaultDockerfilePath(DefaultForUser().Directory(), dereferencedService)
				if err := createStarterDockerfileIfNotExists(dockerfilePath, dereferencedService); err != nil {
					return fmt.Errorf("failed to create starter dockerfile: %w", err)
				}
			}

			if err := DefaultForUser().Env().Set(dockerfileEnvKey(dereferencedService), dockerfilePath); err != nil {
				return err
			}
			if err := writeDockerfileComposeFile(DefaultForUser().Directory(), dereferencedService, dockerfilePath); err != nil {
				return fmt.Errorf("failed to write compose override file: %w", err)
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "Custom Dockerfile activated for service %q.\n", dereferencedService)
			fmt.Fprintf(cmd.ErrOrStderr(), "Dockerfile: %s\n", dockerfilePath)
			fmt.Fprintf(cmd.ErrOrStderr(), "Run '%s rebuild' to build and apply the image.\n", cmd.Parent().Parent().Parent().CommandPath())
			fmt.Fprintf(cmd.ErrOrStderr(), "Run '%s reset' to remove the Dockerfile override.\n", cmd.Parent().CommandPath())
			return nil
		},
	}
	cmd.AddCommand(set)

	dockerfileGet := &cobra.Command{
		Use:   "get",
		Short: "Show the path of the Dockerfile currently configured for this service",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedService := *service
			if err := DefaultForUser().EnsureReady(); err != nil {
				return err
			}
			environment, err := DefaultForUser().Env().Read()
			if err != nil {
				return err
			}
			path := environment[dockerfileEnvKey(dereferencedService)]
			if path == "" {
				fmt.Fprintln(cmd.ErrOrStderr(), "No custom Dockerfile set")
			} else {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), path)
				return err
			}
			return nil
		},
	}
	cmd.AddCommand(dockerfileGet)

	dockerfileCat := &cobra.Command{
		Use:   "cat",
		Short: "Print the contents of the configured Dockerfile",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedService := *service
			if err := DefaultForUser().EnsureReady(); err != nil {
				return err
			}
			environment, err := DefaultForUser().Env().Read()
			if err != nil {
				return err
			}
			path := environment[dockerfileEnvKey(dereferencedService)]
			if path == "" {
				return fmt.Errorf("no custom Dockerfile is set for service %q", dereferencedService)
			}
			content, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("failed to read dockerfile %s: %w", path, err)
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), string(content))
			return err
		},
	}
	cmd.AddCommand(dockerfileCat)

	dockerfileEdit := &cobra.Command{
		Use:   "edit",
		Short: "Open the configured Dockerfile in your editor",
		Long: `Open the configured Dockerfile in the editor specified by $VISUAL or $EDITOR.

If neither variable is set, vi is used as a fallback.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedService := *service
			if err := DefaultForUser().EnsureReady(); err != nil {
				return err
			}
			environment, err := DefaultForUser().Env().Read()
			if err != nil {
				return err
			}
			path := environment[dockerfileEnvKey(dereferencedService)]
			if path == "" {
				return fmt.Errorf("no custom Dockerfile is set for service %q — run 'image dockerfile set' first", dereferencedService)
			}
			editor := os.Getenv("VISUAL")
			if editor == "" {
				editor = os.Getenv("EDITOR")
			}
			if editor == "" {
				editor = "vi"
			}
			editorCmd := osexec.Command(editor, path) // #nosec G204,G702 -- editor is explicitly selected by the local user.
			editorCmd.Stdout = cmd.OutOrStdout()
			editorCmd.Stdin = cmd.InOrStdin()
			editorCmd.Stderr = cmd.ErrOrStderr()
			if err := editorCmd.Run(); err != nil {
				return fmt.Errorf("editor exited with error: %w", err)
			}
			return nil
		},
	}
	cmd.AddCommand(dockerfileEdit)

	dockerfileReset := &cobra.Command{
		Use:   "reset",
		Short: "Remove the custom Dockerfile override",
		Long: `Remove the build override, keeping the Dockerfile on disk. Run the service's create --force-recreate command afterward to replace its containers.

A separate image set override still applies. Reset that with image reset if you want the bundled image.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dereferencedService := *service
			if err := DefaultForUser().EnsureReady(); err != nil {
				return err
			}
			if err := DefaultForUser().Env().Delete(dockerfileEnvKey(dereferencedService)); err != nil {
				return err
			}
			if err := removeDockerfileComposeFile(DefaultForUser().Directory(), dereferencedService); err != nil {
				return fmt.Errorf("failed to remove compose override file: %w", err)
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "Custom Dockerfile override removed for service %q.\n", dereferencedService)
			fmt.Fprintf(cmd.ErrOrStderr(), "Run '%s create --force-recreate' to apply the configured image.\n", cmd.Parent().Parent().Parent().CommandPath())
			return nil
		},
	}
	cmd.AddCommand(dockerfileReset)

	return cmd
}
