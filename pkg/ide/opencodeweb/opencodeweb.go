package opencodeweb

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/devsy-org/devsy/pkg/command"
	"github.com/devsy-org/devsy/pkg/config"
	"github.com/devsy-org/devsy/pkg/ide"
	"github.com/devsy-org/devsy/pkg/log"
	"github.com/devsy-org/devsy/pkg/util"
)

const (
	ForwardPortsOption   = "FORWARD_PORTS"
	BindAddressOption    = "BIND_ADDRESS"
	InstallCommandOption = "INSTALL_COMMAND"
)

const defaultInstallCommand = "curl -fsSL https://opencode.ai/install | bash -s -- --no-modify-path"

var Options = ide.Options{
	ForwardPortsOption: {
		Name:        ForwardPortsOption,
		Description: "If Devsy should automatically do port-forwarding",
		Default:     "true",
		Enum:        []string{"true", "false"},
	},
	BindAddressOption: {
		Name:        BindAddressOption,
		Description: "The address to bind OpenCode Web to locally, e.g. 0.0.0.0:10803",
		Default:     "",
	},
	InstallCommandOption: {
		Name:        InstallCommandOption,
		Description: "The command used to install OpenCode",
		Default:     defaultInstallCommand,
	},
}

// DefaultOpenCodeWebPort sits next to openvscode (10800), code-server (10801),
// and vscode-web (10802), avoiding default collisions on hosts running more
// than one browser IDE.
const DefaultOpenCodeWebPort = 10803

type ServerOptions struct {
	UserName        string
	Host            string
	Port            string
	WorkspaceFolder string
	Values          map[string]config.OptionValue
}

// OpenCodeWeb installs and runs OpenCode's web interface inside the workspace.
type OpenCodeWeb struct {
	values          map[string]config.OptionValue
	userName        string
	host            string
	port            string
	workspaceFolder string
}

func NewOpenCodeWeb(opts ServerOptions) *OpenCodeWeb {
	host := opts.Host
	if host == "" {
		host = "0.0.0.0"
	}
	port := opts.Port
	if port == "" {
		port = strconv.Itoa(DefaultOpenCodeWebPort)
	}
	return &OpenCodeWeb{
		values:          opts.Values,
		userName:        opts.UserName,
		host:            host,
		port:            port,
		workspaceFolder: opts.WorkspaceFolder,
	}
}

func (o *OpenCodeWeb) Install() error {
	if binary := o.binaryPath(); binary != "" {
		return nil
	}

	installCommand := Options.GetValue(o.values, InstallCommandOption)
	if installCommand == "" {
		installCommand = defaultInstallCommand
	}

	out := log.Writer(log.LevelInfo)
	defer func() { _ = out.Close() }()

	log.Infof("Installing OpenCode")
	cmd := suOrSh(o.userName, installCommand, "")
	cmd.Stdout = out
	cmd.Stderr = out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("install OpenCode: %w", err)
	}

	if binary := o.binaryPath(); binary != "" {
		return nil
	}
	return fmt.Errorf("OpenCode installed but opencode binary was not found")
}

// InstallExtensions is a no-op: OpenCode does not expose VS Code-style
// extension installation through the web CLI.
func (o *OpenCodeWeb) InstallExtensions() error {
	return nil
}

func (o *OpenCodeWeb) Start() error {
	binary := o.binaryPath()
	if binary == "" {
		return fmt.Errorf("find opencode binary: not installed")
	}

	workingDir := o.workspaceFolder
	if workingDir == "" {
		var err error
		workingDir, err = userHome(o.userName)
		if err != nil {
			return err
		}
	}

	return command.StartBackgroundOnce("opencode-web", func() (*exec.Cmd, error) {
		log.Infof("Starting OpenCode Web in background")
		runCommand := fmt.Sprintf(
			"%q web --hostname %q --port %q",
			binary,
			o.host,
			o.port,
		)
		return suOrSh(o.userName, runCommand, workingDir), nil
	})
}

func (o *OpenCodeWeb) binaryPath() string {
	home, err := userHome(o.userName)
	if err == nil {
		installedBinary := filepath.Join(home, ".opencode", "bin", "opencode")
		if _, err := os.Stat(installedBinary); err == nil {
			return installedBinary
		}
	}

	if command.ExistsForUser("opencode", o.userName) {
		return "opencode"
	}
	return ""
}

// suOrSh builds an *exec.Cmd that runs runCommand either as the unprivileged
// user (via `su <user> -c`) or as the current user (via `sh -c`).
func suOrSh(userName, runCommand, workingDir string) *exec.Cmd {
	var cmd *exec.Cmd
	if userName != "" {
		// #nosec G204 -- args are fixed constants; runCommand is internally built or option-provided.
		cmd = exec.Command("su", userName, "-c", runCommand)
	} else {
		// #nosec G204 -- args are fixed constants; runCommand is internally built or option-provided.
		cmd = exec.Command("sh", "-c", runCommand)
	}
	if workingDir != "" {
		cmd.Dir = workingDir
	}
	return cmd
}

func userHome(userName string) (string, error) {
	if userName != "" {
		return command.GetHome(userName)
	}
	return util.UserHomeDir()
}
