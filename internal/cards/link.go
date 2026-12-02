package cards

import (
	"encoding/json"
	"strconv"
)

// LinkV1 is the data of a link@1 card (schema LinkCardV1): a pull request, issue, commit or deploy as the agent
// describes it. The hub never fetches URL.
type LinkV1 struct {
	Kind   string `json:"kind"`
	Title  string `json:"title"`
	URL    string `json:"url"`
	State  string `json:"state,omitempty"`
	Repo   string `json:"repo,omitempty"`
	Number int    `json:"number,omitempty"`
}

// Kinds and states of link@1, as in the schema, and how the text version names the kinds.
var (
	linkKinds     = []string{"pull_request", "issue", "commit", "deploy"}
	linkStates    = []string{"open", "draft", "merged", "closed", "pending", "running", "succeeded", "failed"}
	linkKindNames = map[string]string{"pull_request": "Pull request", "issue": "Issue", "commit": "Commit", "deploy": "Deploy"}
)

// Limits of link@1, as in the schema.
const (
	linkMaxTitle = 200
	linkMaxURL   = 2000
	linkMaxRepo  = 200
)

func checkLinkV1(c *checker, data any) {
	obj, ok := c.object(data, []string{"kind", "title", "url"}, "state", "repo", "number")
	if !ok {
		return
	}
	if kind, ok := obj["kind"]; ok {
		c.at("kind", func(c *checker) { c.oneOf(kind, linkKinds) })
	}
	if title, ok := obj["title"]; ok {
		c.at("title", func(c *checker) { c.text(title, 1, linkMaxTitle) })
	}
	if u, ok := obj["url"]; ok {
		c.at("url", func(c *checker) { c.webURL(u, linkMaxURL) })
	}
	if state, ok := obj["state"]; ok {
		c.at("state", func(c *checker) { c.oneOf(state, linkStates) })
	}
	if repo, ok := obj["repo"]; ok {
		c.at("repo", func(c *checker) { c.text(repo, 1, linkMaxRepo) })
	}
	if number, ok := obj["number"]; ok {
		c.at("number", func(c *checker) {
			n, ok := number.(json.Number)
			if v, err := n.Int64(); !ok || err != nil || v < 1 {
				c.fail("invalid_number", "must be a whole number of at least 1")
			}
		})
	}
}

// linkV1Text renders the kind, where it is and its title (and state), then the URL:
//
//	Pull request acme/web-app#42: agent CLI (open)
//	  https://github.com/acme/web-app/pull/42
func linkV1Text(data []byte) (string, error) {
	var l LinkV1
	if err := json.Unmarshal(data, &l); err != nil {
		return "", err
	}
	head := linkKindNames[l.Kind]
	if where := linkWhere(l); where != "" {
		head += " " + where
	}
	head += ": " + l.Title
	if l.State != "" {
		head += " (" + l.State + ")"
	}
	return head + "\n  " + l.URL, nil
}

// linkWhere is "acme/web-app#42", "acme/web-app", "#42" or "".
func linkWhere(l LinkV1) string {
	if l.Number > 0 {
		return l.Repo + "#" + strconv.Itoa(l.Number)
	}
	return l.Repo
}
