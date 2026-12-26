package approval

import (
	"encoding/json/v2"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	maxAge  = 60 * time.Second
	maxSkew = 5 * time.Second
)

var (
	linkEntry = regexp.MustCompile(`\A\s*<([^<>\s]+)>((?:\s*;\s*[a-zA-Z]+\s*=\s*"[^"]*")+)\s*(?:,|\z)`)
	linkParam = regexp.MustCompile(`([a-zA-Z]+)\s*=\s*"([^"]*)"`)
)

type Response struct {
	Body   []byte
	Header http.Header
}

func Fresh(h http.Header, received time.Time) (time.Time, error) {
	dates := h.Values("Date")
	if len(dates) != 1 {
		return time.Time{}, unavailable("the response has no single Date")
	}
	date, err := time.Parse(http.TimeFormat, dates[0])
	if err != nil || date.Format(http.TimeFormat) != dates[0] {
		return time.Time{}, unavailable("the response has a malformed Date")
	}
	switch age := received.Sub(date); {
	case age > maxAge:
		return time.Time{}, unavailable("the response is too old")
	case age < -maxSkew:
		return time.Time{}, unavailable("the response is dated in the future")
	}
	ages := h.Values("Age")
	if len(ages) == 0 {
		return date, nil
	}
	seconds, err := strconv.ParseUint(ages[0], 10, 32)
	if err != nil || len(ages) > 1 || time.Duration(seconds)*time.Second > maxAge {
		return time.Time{}, unavailable("the response has a high or malformed Age")
	}
	return date, nil
}

func SinglePage(h http.Header) error {
	for _, value := range h.Values("Link") {
		for rest := value; rest != ""; {
			entry := linkEntry.FindStringSubmatch(rest)
			if entry == nil {
				return refused("malformed pagination")
			}
			if err := samePage(entry[1], entry[2]); err != nil {
				return err
			}
			consumed := len(entry[0])
			if last := consumed == len(rest); last && strings.HasSuffix(entry[0], ",") {
				return refused("malformed pagination")
			}
			rest = rest[consumed:]
		}
	}
	return nil
}

func samePage(target, params string) error {
	var relations []string
	for _, param := range linkParam.FindAllStringSubmatch(params, -1) {
		if strings.EqualFold(param[1], "rel") {
			relations = append(relations, strings.Fields(strings.ToLower(param[2]))...)
		}
	}
	if len(relations) == 0 {
		return refused("malformed pagination")
	}
	for _, relation := range relations {
		switch relation {
		case "next", "prev", "previous":
			return refused("the list has another page")
		case "first", "last":
			u, err := url.Parse(target)
			if err != nil {
				return refused("malformed pagination")
			}
			if pages := u.Query()["page"]; len(pages) != 1 || pages[0] != "1" {
				return refused("the list has another page")
			}
		}
	}
	return nil
}

func Decode[T any](r Response) (T, error) {
	var value T
	if err := json.Unmarshal(r.Body, &value); err != nil {
		return value, unavailable("unknown response shape")
	}
	return value, nil
}

type Account struct {
	ID   protocol.ID `json:"id"`
	Type string      `json:"type"`
}

type RepositoryRef struct {
	ID protocol.ID `json:"id"`
}

type Run struct {
	ID              protocol.ID   `json:"id"`
	WorkflowID      protocol.ID   `json:"workflow_id"`
	Event           string        `json:"event"`
	HeadBranch      string        `json:"head_branch"`
	HeadSHA         protocol.SHA  `json:"head_sha"`
	Attempt         uint64        `json:"run_attempt"`
	Status          string        `json:"status"`
	Conclusion      string        `json:"conclusion"`
	Actor           Account       `json:"actor"`
	TriggeringActor Account       `json:"triggering_actor"`
	Repository      RepositoryRef `json:"repository"`
	HeadRepository  RepositoryRef `json:"head_repository"`
}

func (r Run) Completed() bool { return r.Status == "completed" }

func (r Run) Succeeded() bool { return r.Completed() && r.Conclusion == "success" }

func (r Run) From(repository protocol.ID) bool {
	return r.Repository.ID == repository && r.HeadRepository.ID == repository
}

func DecodeRun(r Response) (Run, error) { return Decode[Run](r) }

func DecodeRuns(r Response) ([]Run, error) {
	list, err := Decode[struct {
		Total *int   `json:"total_count"`
		Runs  *[]Run `json:"workflow_runs"`
	}](r)
	if err != nil {
		return nil, err
	}
	if err := SinglePage(r.Header); err != nil {
		return nil, err
	}
	if list.Total == nil || list.Runs == nil || *list.Total != len(*list.Runs) {
		return nil, unavailable("the run list is not complete")
	}
	return *list.Runs, nil
}

type Job struct {
	ID         protocol.ID  `json:"id"`
	RunID      protocol.ID  `json:"run_id"`
	Attempt    uint64       `json:"run_attempt"`
	HeadSHA    protocol.SHA `json:"head_sha"`
	Name       string       `json:"name"`
	Status     string       `json:"status"`
	Conclusion string       `json:"conclusion"`
}

func (j Job) Succeeded() bool { return j.Status == "completed" && j.Conclusion == "success" }

func DecodeJobs(r Response, run protocol.ID, commit protocol.SHA) ([]Job, error) {
	list, err := Decode[struct {
		Total *int   `json:"total_count"`
		Jobs  *[]Job `json:"jobs"`
	}](r)
	if err != nil {
		return nil, err
	}
	if err := SinglePage(r.Header); err != nil {
		return nil, err
	}
	if list.Total == nil || list.Jobs == nil || *list.Total != len(*list.Jobs) {
		return nil, unavailable("the job list is not complete")
	}
	foreign := func(j Job) bool { return j.RunID != run || j.Attempt != 1 || j.HeadSHA != commit }
	if slices.ContainsFunc(*list.Jobs, foreign) {
		return nil, refused("a job belongs to another run, attempt or commit")
	}
	return *list.Jobs, nil
}
