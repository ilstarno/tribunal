// Project: Tribunal contributors
// Author: Indrit Zeqiri

package githubconfig

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net"
	"net/http"
	"os"

	"github.com/google/go-github/v87/github"
)

const (
	tokenVariable = "TRIBUNAL_GITHUB_TOKEN"
	maxTokenBytes = 1024
	reportScope   = "github_active_branch_rulesets"
	reportVersion = 1
)

var (
	errTarget      = errors.New("invalid GitHub repository or branch name")
	errUnavailable = errors.New("GitHub branch-rule evidence unavailable or incomplete")
)

func WriteBranchRule(ctx context.Context, repository, branch string, out io.Writer) error {
	transport := &http.Transport{
		DialContext:       (&net.Dialer{Timeout: collectionBudget}).DialContext,
		ForceAttemptHTTP2: true, TLSHandshakeTimeout: collectionBudget,
		MaxResponseHeaderBytes: maxHeaderBytes,
		DisableKeepAlives:      true,
	}
	defer transport.CloseIdleConnections()
	return writeBranchRule(ctx, repository, branch, os.Getenv(tokenVariable), transport, out)
}

func writeBranchRule(ctx context.Context, repository, branch, token string, next http.RoundTripper, out io.Writer) error {
	selected, ok := parseTarget(repository, branch)
	if !ok {
		return errTarget
	}
	if !validToken(token) {
		return errUnavailable
	}
	httpClient := &http.Client{
		Transport:     scopedTransport{path: selected.requestPath(), next: next},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Timeout:       collectionBudget,
	}
	options := []github.ClientOptionsFunc{github.WithHTTPClient(httpClient)}
	if token != "" {
		options = append(options, github.WithAuthToken(token))
	}
	client, err := github.NewClient(options...)
	if err != nil {
		return errUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, collectionBudget)
	defer cancel()
	rules, resp, err := client.Repositories.ListRulesForBranch(ctx, selected.owner, selected.repo, selected.branch,
		&github.ListOptions{PerPage: pageSize})
	if err != nil || resp == nil || resp.StatusCode != http.StatusOK || rules == nil {
		return errUnavailable
	}
	return json.MarshalWrite(out, branchRuleReport{
		SchemaVersion: reportVersion, Scope: reportScope, PullRequestRule: len(rules.PullRequest) != 0,
	})
}

func validToken(token string) bool {
	if len(token) > maxTokenBytes {
		return false
	}
	for _, r := range token {
		if r < '!' || r > '~' {
			return false
		}
	}
	return true
}

type branchRuleReport struct {
	SchemaVersion   int    `json:"schema_version"`
	Scope           string `json:"scope"`
	PullRequestRule bool   `json:"pull_request_rule"`
}
