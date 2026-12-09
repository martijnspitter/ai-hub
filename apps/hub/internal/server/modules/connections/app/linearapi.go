package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

// LinearWorkspace is what Linear says about the workspace an API key reads.
type LinearWorkspace struct {
	URLKey string   // linear.app/<url key>
	Teams  []string // the keys of the teams the API key reads, upper case, sorted
}

// LinearAPI is how the hub reads Linear with the org's API key: the seam the fetches use, and the tests fake. Linear's
// GraphQL is read here and never written (ADR-0037 decisions 1 and 14).
type LinearAPI interface {
	// Workspace checks the key against Linear and says which workspace and teams it reads.
	Workspace(ctx context.Context, apiKey string) (LinearWorkspace, error)
	// Issue fetches one issue by its key (ENG-1234) or id: the issue as Linear's API describes it (the object a webhook's
	// `data` has the same names for). found is false when the issue isn't there or the key can't read it.
	Issue(ctx context.Context, apiKey, id string) (issue []byte, found bool, err error)
}

// DefaultLinearAPI is Linear's GraphQL endpoint.
const DefaultLinearAPI = "https://api.linear.app/graphql"

const maxLinearResponse = 1 << 20

// LinearClient implements LinearAPI with the standard library only.
type LinearClient struct {
	// URL of the GraphQL endpoint; DefaultLinearAPI when empty.
	URL string
	// HTTP is the client to use; a client with a timeout that follows no redirects when nil.
	HTTP *http.Client
}

var _ LinearAPI = (*LinearClient)(nil)

func (c *LinearClient) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

type graphQLError struct {
	Message string `json:"message"`
}

// query runs a GraphQL query with the key. Errors say what failed and never carry the key or Linear's body.
func (c *LinearClient) query(ctx context.Context, apiKey, query string, variables map[string]any) (json.RawMessage, []graphQLError, error) {
	endpoint := c.URL
	if endpoint == "" {
		endpoint = DefaultLinearAPI
	}
	payload, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		return nil, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, nil, err
	}
	// A personal API key goes as it is, an OAuth token as a bearer token.
	auth := apiKey
	if strings.HasPrefix(apiKey, "lin_oauth_") {
		auth = "Bearer " + apiKey
	}
	req.Header.Set("Authorization", auth)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "ai-hub")
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, nil, errors.New("no answer from Linear")
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxLinearResponse))
	if err != nil {
		return nil, nil, errors.New("could not read the answer of Linear")
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, nil, fmt.Errorf("the API key is not accepted (HTTP %d)", resp.StatusCode)
	}
	var out struct {
		Data   json.RawMessage `json:"data"`
		Errors []graphQLError  `json:"errors"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, nil, fmt.Errorf("the answer of Linear (HTTP %d) is not GraphQL", resp.StatusCode)
	}
	return out.Data, out.Errors, nil
}

// Workspace implements LinearAPI.
func (c *LinearClient) Workspace(ctx context.Context, apiKey string) (LinearWorkspace, error) {
	data, errs, err := c.query(ctx, apiKey, `query { viewer { id } organization { urlKey } teams(first: 250) { nodes { key } } }`, nil)
	if err != nil {
		return LinearWorkspace{}, err
	}
	var out struct {
		Viewer       *struct{ ID string } `json:"viewer"`
		Organization struct {
			URLKey string `json:"urlKey"`
		} `json:"organization"`
		Teams struct {
			Nodes []struct {
				Key string `json:"key"`
			} `json:"nodes"`
		} `json:"teams"`
	}
	if len(errs) > 0 || json.Unmarshal(data, &out) != nil || out.Viewer == nil || out.Organization.URLKey == "" {
		return LinearWorkspace{}, errors.New("the API key is not accepted")
	}
	w := LinearWorkspace{URLKey: out.Organization.URLKey}
	for _, t := range out.Teams.Nodes {
		w.Teams = append(w.Teams, strings.ToUpper(t.Key))
	}
	slices.Sort(w.Teams)
	return w, nil
}

var linearIDRE = regexp.MustCompile(`^(?:[A-Za-z][A-Za-z0-9]{1,9}-[1-9][0-9]{0,8}|[0-9a-fA-F-]{8,40})$`)

// Issue implements LinearAPI.
func (c *LinearClient) Issue(ctx context.Context, apiKey, id string) ([]byte, bool, error) {
	if !linearIDRE.MatchString(id) {
		return nil, false, nil
	}
	data, errs, err := c.query(ctx, apiKey, `query($id: String!) { issue(id: $id) { id identifier number title url updatedAt priority
		state { name type } team { key } assignee { name } } }`, map[string]any{"id": id})
	if err != nil {
		return nil, false, err
	}
	for _, e := range errs {
		if strings.Contains(strings.ToLower(e.Message), "not found") {
			return nil, false, nil
		}
	}
	if len(errs) > 0 {
		return nil, false, errors.New("the read of the issue was answered with an error")
	}
	var out struct {
		Issue json.RawMessage `json:"issue"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, false, errors.New("the answer of Linear is not what its API describes")
	}
	if len(out.Issue) == 0 || bytes.Equal(out.Issue, []byte("null")) {
		return nil, false, nil
	}
	return out.Issue, true, nil
}
