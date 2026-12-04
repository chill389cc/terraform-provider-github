package github

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/google/go-github/v92/github"
)

// go-github v92 does not expose the archive fields on label reads or updates.
type issueLabel struct {
	github.Label
	ArchivedAt *github.Timestamp `json:"archived_at"`
}

type issueLabelUpdate struct {
	github.UpdateIssueLabelRequest
	Archived *bool `json:"archived,omitempty"`
}

// go-github's GetLabel method doesn't include 'archived' information, so for our provider to support that, we need a custom method to return label information including 'archived' information.
func requestIssueLabel(ctx context.Context, client *github.Client, method, owner, repo, name string, body any) (*issueLabel, *github.Response, error) {
	path := fmt.Sprintf("repos/%s/%s/labels/%s", owner, repo, url.PathEscape(name))
	req, err := client.NewRequest(ctx, method, path, body)
	if err != nil {
		return nil, nil, err
	}

	var label issueLabel
	resp, err := client.Do(req, &label)
	return &label, resp, err
}

func updateIssueLabel(ctx context.Context, client *github.Client, owner, repo, name string, update issueLabelUpdate) (*issueLabel, *github.Response, error) {
	label, resp, err := requestIssueLabel(ctx, client, http.MethodPatch, owner, repo, name, &update)
	if err != nil {
		return nil, resp, err
	}
	if update.Archived != nil && (label.ArchivedAt != nil) != *update.Archived {
		return nil, resp, fmt.Errorf("GitHub returned an unexpected archive status for label %q in %s/%s: requested archived=%t", name, owner, repo, *update.Archived)
	}
	return label, resp, nil
}

func flattenLabels(labels []*issueLabel) []any {
	if labels == nil {
		return make([]any, 0)
	}

	results := make([]any, 0)

	for _, l := range labels {
		result := make(map[string]any)

		result["name"] = l.GetName()
		result["color"] = l.GetColor()
		result["description"] = l.GetDescription()
		result["archived"] = l.ArchivedAt != nil
		result["url"] = l.GetURL()

		results = append(results, result)
	}

	return results
}

func listLabels(meta *Owner, ctx context.Context, owner, repository string) ([]*issueLabel, error) {
	labels := make([]*issueLabel, 0)
	page := 1
	for {
		path := fmt.Sprintf("repos/%s/%s/labels?per_page=%d&page=%d", owner, repository, meta.maxPerPage, page)
		req, err := meta.v3client.NewRequest(ctx, http.MethodGet, path, nil)
		if err != nil {
			return nil, err
		}

		var ls []*issueLabel
		resp, err := meta.v3client.Do(req, &ls)
		if err != nil {
			return nil, err
		}

		labels = append(labels, ls...)

		if resp.NextPage == 0 {
			break
		}
		page = resp.NextPage
	}

	return labels, nil
}
