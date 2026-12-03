package ghutils

import (
	"context"
	"driftive/pkg/config"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sync"

	"github.com/bradleyfalzon/ghinstallation/v2"
	"github.com/google/go-github/v88/github"
	"github.com/rs/zerolog/log"
)

const (
	ErrGHTokenNotProvided = "github token not provided"
)

var (
	appTransportMu sync.Mutex
	appTransport   *ghinstallation.Transport
)

// GitHubClient returns a client that authenticates with a GitHub App when the App flags are set,
// and with the personal access token otherwise.
func GitHubClient(cfg *config.DriftiveConfig) (*github.Client, error) {
	if cfg.UsesGithubApp() {
		tr, err := installationTransport(context.Background(), cfg)
		if err != nil {
			return nil, err
		}
		return github.NewClient(github.WithTransport(tr))
	}

	if cfg.GithubToken == "" {
		log.Warn().Msg("Github token not provided. Skipping github notification")
		return nil, errors.New(ErrGHTokenNotProvided)
	}

	return github.NewClient(github.WithAuthToken(cfg.GithubToken))
}

// InstallationToken returns a current GitHub App installation token. It is used to clone private repositories.
func InstallationToken(ctx context.Context, cfg *config.DriftiveConfig) (string, error) {
	tr, err := installationTransport(ctx, cfg)
	if err != nil {
		return "", err
	}
	return tr.Token(ctx)
}

// URLWithToken adds the installation token to an https clone URL as basic-auth credentials.
func URLWithToken(repoURL, token string) (string, error) {
	u, err := url.Parse(repoURL)
	if err != nil {
		return "", fmt.Errorf("invalid repository url: %w", err)
	}
	u.User = url.UserPassword("x-access-token", token)
	return u.String(), nil
}

// installationTransport builds the transport once. It looks up the App installation for the
// repository in GITHUB_CONTEXT, and the transport then renews its token before the 1 hour expiry.
func installationTransport(ctx context.Context, cfg *config.DriftiveConfig) (*ghinstallation.Transport, error) {
	appTransportMu.Lock()
	defer appTransportMu.Unlock()
	if appTransport != nil {
		return appTransport, nil
	}

	if !cfg.GithubContext.IsValid() {
		return nil, errors.New("github app auth needs the GITHUB_CONTEXT environment variable with repository and repository_owner")
	}

	appsTransport, err := ghinstallation.NewAppsTransportKeyFromFile(http.DefaultTransport, cfg.GithubAppID, cfg.GithubPrivateKeyFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load github app private key: %w", err)
	}
	appClient, err := github.NewClient(github.WithTransport(appsTransport))
	if err != nil {
		return nil, err
	}

	owner, name := cfg.GithubContext.RepositoryOwner, cfg.GithubContext.GetRepositoryName()
	installation, _, err := appClient.Apps.GetRepositoryInstallation(ctx, owner, name)
	if err != nil {
		return nil, fmt.Errorf("failed to find github app installation for %s/%s: %w", owner, name, err)
	}

	tr, err := ghinstallation.NewKeyFromFile(http.DefaultTransport, cfg.GithubAppID, installation.GetID(), cfg.GithubPrivateKeyFile)
	if err != nil {
		return nil, err
	}
	appTransport = tr
	return tr, nil
}
