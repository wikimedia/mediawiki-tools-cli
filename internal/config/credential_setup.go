package config

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/AlecAivazis/survey/v2"
	"gitlab.wikimedia.org/repos/releng/cli/internal/cli"
	"gitlab.wikimedia.org/repos/releng/cli/internal/secrets"
)

var (
	credentialStorageInteractive = cli.CanAskForInput
	chooseCredentialProvider     = promptCredentialProvider
	detectKeyring                = secrets.DetectKeyring
	detectKeePassXC              = secrets.DetectKeePassXC
	detectWindowsCredentials     = secrets.DetectWindowsCredentials
	pairCredentialGUI            = func() error { return secrets.PairKeePassXCBrowser(context.Background(), "") }
)

func WarnPlaintextStorage() {
	fmt.Fprintf(os.Stderr, "Warning: credentials will be stored unencrypted in %s.\n", Path())
}

func promptCredentialProvider() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	keyring := detectKeyring(ctx)
	keepass := detectKeePassXC()
	fmt.Fprintf(os.Stderr, "Choose where to store credentials. This becomes the default for new credentials.\nOS keyring: %s\nKeePassXC: %s\n", keyring.Detail, keepass.Detail)
	windows := detectWindowsCredentials(ctx)
	providers, labels := credentialStorageChoices(runtime.GOOS, keyring, keepass, windows)
	selected, err := askCredentialStorage(labels)
	if err != nil {
		return "", err
	}
	if selected < 0 || selected >= len(providers) {
		return "", fmt.Errorf("invalid credential storage selection")
	}
	provider := providers[selected]
	if provider == "keepassxc" && keepass.NeedsPairing {
		fmt.Fprintln(os.Stderr, "Unlock the intended KeePassXC database and approve the connection request.")
		if err := pairCredentialGUI(); err != nil {
			return "", err
		}
	}
	return provider, nil
}

// Kept separate so tests can exercise first-use selection without opening a TTY
// prompt or a password-manager window.
var askCredentialStorage = func(labels []string) (int, error) {
	var selected int
	err := survey.AskOne(&survey.Select{Message: "Credential storage:", Options: labels}, &selected)
	return selected, err
}

// Native Windows keyring and Credential Manager use the same store. In WSL,
// Linux Secret Service and Windows Credential Manager are distinct choices.
func credentialStorageChoices(platform string, keyring, keepass, windows secrets.Availability) ([]string, []string) {
	providers := []string{}
	labels := []string{}
	if keyring.Available && !(platform == "windows" && windows.Available) {
		providers = append(providers, "keyring")
		labels = append(labels, "OS keyring")
	}
	if keepass.Available {
		providers = append(providers, "keepassxc")
		labels = append(labels, "KeePassXC ("+keepass.Detail+")")
	}
	if windows.Available {
		providers = append(providers, secrets.WindowsProvider)
		labels = append(labels, "Windows Credential Manager")
	}
	providers = append(providers, "plaintext")
	labels = append(labels, "Plaintext configuration (unencrypted)")
	return providers, labels
}

// PreflightCredentialStorage resolves the destination before acquiring an OAuth
// token. It checks availability without reading or writing any stored entry.
// Selection is returned so the caller can record a first-use default only once
// the credential is saved successfully. An unnamed profile has no saved
// binding to resolve until the OAuth identity is known.
func (c Credential) PreflightCredentialStorage(ctx context.Context, insecure bool, override string) (selected string, firstUse bool, err error) {
	if insecure {
		if override != "" {
			return "", false, fmt.Errorf("a provider cannot be combined with insecure storage")
		}
		return "", false, nil
	}
	target, err := c.CredentialProvider(override)
	if err != nil {
		return "", false, err
	}
	if target == "" {
		if credentialStorageInteractive() {
			target, err = chooseCredentialProvider()
			if err != nil {
				return "", false, err
			}
			firstUse = true
		} else {
			target = "keyring"
		}
	}
	if err := ValidateCredentialProvider(target); err != nil {
		return "", false, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var available secrets.Availability
	switch target {
	case "plaintext":
		return target, firstUse, nil
	case "keyring":
		available = detectKeyring(ctx)
	case secrets.WindowsProvider:
		available = detectWindowsCredentials(ctx)
	case "keepassxc":
		available = detectKeePassXC()
	}
	if !available.Available {
		return "", false, fmt.Errorf("%s credential storage is unavailable: %s", target, available.Detail)
	}
	if available.Locked {
		return "", false, fmt.Errorf("%s credential storage is locked; unlock it before authorizing OAuth", target)
	}
	if target == "keepassxc" {
		if available.NeedsPairing {
			return "", false, fmt.Errorf("KeePassXC is not paired; use config secrets keepassxc connect before authorizing OAuth")
		}
		if err := secrets.CheckKeePassXCPairing(ctx); err != nil {
			return "", false, fmt.Errorf("KeePassXC credential storage is not ready: %w", err)
		}
	}
	return target, firstUse, nil
}
