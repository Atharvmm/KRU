package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

const (
	githubUserURL   = "https://api.github.com/user"
	githubEmailsURL = "https://api.github.com/user/emails"
)

type GitHub struct {
	cfg *oauth2.Config
}

// NewGitHub returns a nil Provider if credentials are missing (see NewGoogle).
func NewGitHub(clientID, clientSecret, redirectURL string) Provider {
	if clientID == "" || clientSecret == "" {
		return nil
	}
	return &GitHub{cfg: &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"read:user", "user:email"},
		Endpoint:     github.Endpoint,
	}}
}

func (g *GitHub) Name() string { return "github" }

func (g *GitHub) AuthCodeURL(state string) string { return g.cfg.AuthCodeURL(state) }

func (g *GitHub) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	return g.cfg.Exchange(ctx, code)
}

func (g *GitHub) FetchIdentity(ctx context.Context, tok *oauth2.Token) (*Identity, error) {
	client := httpClient(ctx, g.cfg, tok)

	resp, err := client.Get(githubUserURL)
	if err != nil {
		return nil, fmt.Errorf("github user: %w", err)
	}
	defer resp.Body.Close()
	if err := checkStatus(resp, "github user"); err != nil {
		return nil, err
	}
	var u struct {
		ID        int64  `json:"id"`
		Login     string `json:"login"`
		Name      string `json:"name"`
		Email     string `json:"email"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return nil, fmt.Errorf("github user decode: %w", err)
	}

	email, verified := u.Email, false
	// The public profile email is often empty; fetch the verified primary email.
	if eresp, err := client.Get(githubEmailsURL); err == nil {
		defer eresp.Body.Close()
		var emails []struct {
			Email    string `json:"email"`
			Primary  bool   `json:"primary"`
			Verified bool   `json:"verified"`
		}
		if json.NewDecoder(eresp.Body).Decode(&emails) == nil {
			for _, e := range emails {
				if e.Primary && e.Verified {
					email, verified = e.Email, true
					break
				}
			}
			if email == "" {
				for _, e := range emails {
					if e.Verified {
						email, verified = e.Email, true
						break
					}
				}
			}
		}
	}
	if email == "" {
		return nil, fmt.Errorf("github: no verified email on account")
	}
	name := u.Name
	if name == "" {
		name = u.Login
	}
	return &Identity{
		Provider:      "github",
		ProviderID:    strconv.FormatInt(u.ID, 10),
		Email:         email,
		EmailVerified: verified,
		Name:          name,
		AvatarURL:     u.AvatarURL,
	}, nil
}
