// Package oauth implements the server-side OAuth 2.0 authorization-code flow for
// free identity providers (Google, GitHub). The app exchanges the code for an
// access token, fetches the user's identity and then issues its own JWTs — no
// third-party auth service (Firebase etc.) is required.
package oauth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

var ErrUnknownProvider = errors.New("unknown oauth provider")

// Identity is the normalized user identity returned by every provider.
type Identity struct {
	Provider      string
	ProviderID    string
	Email         string
	EmailVerified bool
	Name          string
	AvatarURL     string
}

// Provider is implemented by google.go and github.go.
type Provider interface {
	Name() string
	AuthCodeURL(state string) string
	Exchange(ctx context.Context, code string) (*oauth2.Token, error)
	FetchIdentity(ctx context.Context, tok *oauth2.Token) (*Identity, error)
}

// Registry holds configured providers keyed by name.
type Registry struct {
	providers map[string]Provider
}

func NewRegistry(providers ...Provider) *Registry {
	r := &Registry{providers: make(map[string]Provider)}
	for _, p := range providers {
		if p != nil {
			r.providers[p.Name()] = p
		}
	}
	return r
}

func (r *Registry) Get(name string) (Provider, error) {
	p, ok := r.providers[name]
	if !ok {
		return nil, ErrUnknownProvider
	}
	return p, nil
}

func (r *Registry) Names() []string {
	out := make([]string, 0, len(r.providers))
	for n := range r.providers {
		out = append(out, n)
	}
	return out
}

func httpClient(ctx context.Context, cfg *oauth2.Config, tok *oauth2.Token) *http.Client {
	c := cfg.Client(ctx, tok)
	c.Timeout = 10 * time.Second
	return c
}

func checkStatus(resp *http.Response, what string) error {
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("%s: unexpected status %d", what, resp.StatusCode)
	}
	return nil
}
