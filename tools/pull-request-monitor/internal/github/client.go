package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const rebaseCommand = "@dependabot rebase"

type Client struct {
	token      string
	httpClient *http.Client
}

type PullRequest struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	HTMLURL string `json:"html_url"`
	User    struct {
		Login string `json:"login"`
	} `json:"user"`
	Head struct {
		Ref string `json:"ref"`
		SHA string `json:"sha"`
	} `json:"head"`
	Base struct {
		Ref string `json:"ref"`
	} `json:"base"`
	Draft bool `json:"draft"`
}

type Comparison struct {
	BehindBy int `json:"behind_by"`
}

type CheckStatus struct {
	Status string
}

type checkRunsResponse struct {
	TotalCount int `json:"total_count"`
	CheckRuns  []struct {
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
	} `json:"check_runs"`
}

type Comment struct {
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

func NewClient(token string) *Client {
	return &Client{token: token, httpClient: &http.Client{Timeout: 30 * time.Second}}
}

func (c *Client) ListOpenPullRequests(ctx context.Context, owner, repository string) ([]PullRequest, error) {
	var result []PullRequest
	for page := 1; ; page++ {
		var pageResult []PullRequest
		path := fmt.Sprintf("/repos/%s/%s/pulls?state=open&per_page=100&page=%d", url.PathEscape(owner), url.PathEscape(repository), page)
		if err := c.get(ctx, path, &pageResult); err != nil {
			return nil, err
		}
		result = append(result, pageResult...)
		if len(pageResult) < 100 {
			return result, nil
		}
	}
}

func (c *Client) CompareBranches(ctx context.Context, owner, repository, base, head string) (Comparison, error) {
	var result Comparison
	path := fmt.Sprintf("/repos/%s/%s/compare/%s...%s", url.PathEscape(owner), url.PathEscape(repository), url.PathEscape(base), url.PathEscape(head))
	return result, c.get(ctx, path, &result)
}

func (c *Client) GetCheckStatus(ctx context.Context, owner, repository, ref string) (CheckStatus, error) {
	var result checkRunsResponse
	path := fmt.Sprintf("/repos/%s/%s/commits/%s/check-runs?per_page=100", url.PathEscape(owner), url.PathEscape(repository), url.PathEscape(ref))
	if err := c.get(ctx, path, &result); err != nil {
		return CheckStatus{}, err
	}
	if result.TotalCount == 0 {
		return CheckStatus{Status: "none"}, nil
	}
	for _, check := range result.CheckRuns {
		if check.Status != "completed" {
			return CheckStatus{Status: "pending"}, nil
		}
		if check.Conclusion != "success" && check.Conclusion != "skipped" && check.Conclusion != "neutral" {
			return CheckStatus{Status: "failing"}, nil
		}
	}
	return CheckStatus{Status: "passing"}, nil
}

func (c *Client) HasRecentRebaseRequest(ctx context.Context, owner, repository string, number int, since time.Time) (bool, error) {
	for page := 1; ; page++ {
		var comments []Comment
		path := fmt.Sprintf("/repos/%s/%s/issues/%d/comments?per_page=100&page=%d", url.PathEscape(owner), url.PathEscape(repository), number, page)
		if err := c.get(ctx, path, &comments); err != nil {
			return false, err
		}
		for _, comment := range comments {
			if comment.CreatedAt.After(since) && strings.Contains(strings.ToLower(comment.Body), rebaseCommand) {
				return true, nil
			}
		}
		if len(comments) < 100 {
			return false, nil
		}
	}
}

func (c *Client) RequestRebase(ctx context.Context, owner, repository string, number int) error {
	path := fmt.Sprintf("/repos/%s/%s/issues/%d/comments", url.PathEscape(owner), url.PathEscape(repository), number)
	body := strings.NewReader(`{"body":"@dependabot rebase"}`)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.github.com"+path, body)
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	response, err := c.do(request)
	if response != nil {
		response.Body.Close()
	}
	return err
}

func (c *Client) get(ctx context.Context, path string, target any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com"+path, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	response, err := c.do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return json.NewDecoder(response.Body).Decode(target)
}

func (c *Client) do(request *http.Request) (*http.Response, error) {
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		response.Body.Close()
		return nil, fmt.Errorf("github API returned %s: %s", response.Status, strings.TrimSpace(string(message)))
	}
	return response, nil
}
