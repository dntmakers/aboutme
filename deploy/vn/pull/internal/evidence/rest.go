package evidence

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/approval"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	responseLimit = 4 << 20
	assetLimit    = 64 << 10
	apiVersion    = "2026-03-10"
	requestTime   = 15 * time.Second
	redirects     = 3
)

type limiter interface {
	take(context.Context) error
	block(context.Context, time.Time) error
}

type github struct {
	client     *http.Client
	api        string
	downloads  string
	repository protocol.ID
	budget     limiter
	now        func() time.Time
}

func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

func sameScheme(req *http.Request, via []*http.Request) error {
	if len(via) > redirects || req.URL.Scheme != via[0].URL.Scheme {
		return errors.New("evidence: refused redirect")
	}
	return nil
}

func (g github) read(ctx context.Context, path string, query url.Values) (approval.Response, Read, error) {
	if err := g.budget.take(ctx); err != nil {
		return approval.Response{}, Read{}, err
	}
	target := g.api + "/repositories/" + strconv.FormatUint(uint64(g.repository), 10) + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	client := *g.client
	client.CheckRedirect = noRedirect
	body, header, status, received, err := g.fetch(ctx, &client, target, responseLimit)
	if header != nil {
		if until, paused := pause(status, header, received); paused {
			if blockErr := g.budget.block(ctx, until); blockErr != nil {
				return approval.Response{}, Read{}, blockErr
			}
		}
	}
	if err != nil {
		return approval.Response{}, Read{}, unavailable("GitHub", err)
	}
	date, err := approval.Fresh(header, received)
	if err != nil {
		return approval.Response{}, Read{}, err
	}
	switch status {
	case http.StatusOK:
	case http.StatusNotFound:
		return approval.Response{}, Read{}, refused("GitHub has no %s", path)
	default:
		return approval.Response{}, Read{}, unavailable(fmt.Sprintf("GitHub answered %d", status), nil)
	}
	read := Read{Resource: path, Date: protocol.NewTime(date), Received: protocol.NewTime(received)}
	return approval.Response{Body: body, Header: header}, read, nil
}

func (g github) asset(ctx context.Context, tag protocol.Tag, name string) ([]byte, error) {
	client := *g.client
	client.CheckRedirect = sameScheme
	target := g.downloads + "/" + protocol.Repository + "/releases/download/" + string(tag) + "/" + name
	body, _, status, _, err := g.fetch(ctx, &client, target, assetLimit)
	if err != nil {
		return nil, unavailable("release asset", err)
	}
	if status != http.StatusOK {
		return nil, unavailable(fmt.Sprintf("release asset answered %d", status), nil)
	}
	return body, nil
}

func (g github) fetch(ctx context.Context, client *http.Client, target string, limit int64) (body []byte, _ http.Header, status int, received time.Time, err error) {
	ctx, cancel := context.WithTimeout(ctx, requestTime)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, nil, 0, time.Time{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	req.Header.Set("User-Agent", "aboutme-deploy")
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, 0, time.Time{}, err
	}
	received = g.now()
	body, err = io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if closeErr := resp.Body.Close(); err == nil {
		err = closeErr
	}
	if err == nil && int64(len(body)) > limit {
		err = protocol.ErrSize
	}
	return body, resp.Header, resp.StatusCode, received, err
}

func runPath(id protocol.ID) string { return "/actions/runs/" + strconv.FormatUint(uint64(id), 10) }

func runsPath(workflow protocol.ID) string {
	return "/actions/workflows/" + strconv.FormatUint(uint64(workflow), 10) + "/runs"
}

func fullPage() url.Values { return url.Values{"per_page": {"100"}} }
