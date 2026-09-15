package oauth

import (
	"context"
	"encoding/json"
	"fmt"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const googleUserInfoURL = "https://www.googleapis.com/oauth2/v3/userinfo"

type Google struct {
	cfg *oauth2.Config
}

// NewGoogle returns a nil Provider if credentials are missing so the provider is
// simply not registered (returns the interface, not *Google, to avoid a typed nil).
func NewGoogle(clientID, clientSecret, redirectURL string) Provider {
	if clientID == "" || clientSecret == "" {
		return nil
	}
	return &Google{cfg: &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint:     google.Endpoint,
	}}
}

func (g *Google) Name() string { return "google" }

func (g *Google) AuthCodeURL(state string) string {
	return g.cfg.AuthCodeURL(state, oauth2.AccessTypeOnline)
}

func (g *Google) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	return g.cfg.Exchange(ctx, code)
}

func (g *Google) FetchIdentity(ctx context.Context, tok *oauth2.Token) (*Identity, error) {
	resp, err := httpClient(ctx, g.cfg, tok).Get(googleUserInfoURL)
	if err != nil {
		return nil, fmt.Errorf("google userinfo: %w", err)
	}
	defer resp.Body.Close()
	if err := checkStatus(resp, "google userinfo"); err != nil {
		return nil, err
	}
	var body struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("google userinfo decode: %w", err)
	}
	if body.Sub == "" || body.Email == "" {
		return nil, fmt.Errorf("google userinfo: missing sub/email")
	}
	return &Identity{
		Provider:      "google",
		ProviderID:    body.Sub,
		Email:         body.Email,
		EmailVerified: body.EmailVerified,
		Name:          body.Name,
		AvatarURL:     body.Picture,
	}, nil
}
