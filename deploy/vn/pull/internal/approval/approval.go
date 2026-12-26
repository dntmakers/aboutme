package approval

import (
	"fmt"
	"slices"
	"strings"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	environmentName = "production"
	reviewPage      = 30
)

type Want struct {
	Repository  protocol.ID
	Workflow    protocol.ID
	Run         protocol.ID
	Environment protocol.ID
	Maintainers []protocol.ID
	Commit      protocol.SHA
	Comment     string
}

func For(p protocol.Policy, r protocol.Request) (Want, error) {
	a := r.Authorization
	if a.Kind != protocol.AuthorizationGitHub {
		return Want{}, refused("the request has no GitHub authorization")
	}
	if p.ApprovalWorkflowID == nil || p.EnvironmentID == nil || len(p.MaintainerIDs) == 0 {
		return Want{}, refused("the policy enrolls no approval")
	}
	if a.WorkflowID != *p.ApprovalWorkflowID || a.EnvironmentID != *p.EnvironmentID || a.Attempt != 1 || r.RepositoryID != p.RepositoryID {
		return Want{}, refused("the request names another workflow, environment, attempt or repository")
	}
	comment, err := Comment(r)
	if err != nil {
		return Want{}, err
	}
	return Want{
		Repository: p.RepositoryID, Workflow: a.WorkflowID, Run: a.RunID, Environment: a.EnvironmentID,
		Maintainers: p.MaintainerIDs, Commit: r.Coordinator.Commit, Comment: comment,
	}, nil
}

func Comment(r protocol.Request) (string, error) {
	hash, err := protocol.HashOf(r)
	if err != nil {
		return "", refused("the request is not valid")
	}
	return fmt.Sprintf("approve production %s %s run %d attempt 1 %s", r.Mode, r.Release.Tag, r.Authorization.RunID, hash), nil
}

func (w Want) enrolled(a Account) bool {
	return a.Type == "User" && slices.Contains(w.Maintainers, a.ID)
}

func (w Want) Check(run, history, jobs Response, first Observation) error {
	if err := w.run(run, first); err != nil {
		return err
	}
	if err := w.history(history); err != nil {
		return err
	}
	return w.jobs(jobs)
}

func (w Want) run(r Response, first Observation) error {
	run, err := DecodeRun(r)
	if err != nil {
		return err
	}
	switch {
	case run.ID != w.Run, run.WorkflowID != w.Workflow, !run.From(w.Repository):
		return refused("another run, workflow or repository")
	case run.Event != "workflow_dispatch", run.HeadBranch != "main", run.HeadSHA != w.Commit:
		return refused("another event, branch or commit")
	case run.Attempt != 1:
		return refused("the run was run again")
	case !run.Succeeded():
		return refused("the run did not succeed")
	case !w.enrolled(run.Actor), !w.enrolled(run.TriggeringActor):
		return refused("an actor is not an enrolled maintainer")
	case !first.matches(run):
		return refused("the run changed after it was first seen")
	}
	return nil
}

type review struct {
	Environments []struct {
		ID   protocol.ID `json:"id"`
		Name string      `json:"name"`
	} `json:"environments"`
	State   string  `json:"state"`
	User    Account `json:"user"`
	Comment string  `json:"comment"`
}

func (r review) relevant(environment protocol.ID) (bool, error) {
	if len(r.Environments) == 0 {
		return false, refused("a review names no environment")
	}
	relevant := false
	for _, e := range r.Environments {
		pinned, named := e.ID == environment, e.Name == environmentName
		if e.ID == 0 || e.Name == "" || pinned != named {
			return false, refused("a review names an ambiguous environment")
		}
		relevant = relevant || pinned
	}
	return relevant, nil
}

func (w Want) history(r Response) error {
	reviews, err := Decode[[]review](r)
	if err != nil {
		return err
	}
	if err := SinglePage(r.Header); err != nil {
		return err
	}
	if len(reviews) >= reviewPage {
		return refused("the review history may have another page")
	}
	var relevant []review
	for _, review := range reviews {
		ours, err := review.relevant(w.Environment)
		if err != nil {
			return err
		}
		if ours {
			relevant = append(relevant, review)
		} else if strings.HasPrefix(strings.TrimSpace(strings.ToLower(review.Comment)), "approve production") {
			return refused("another environment holds an approval comment")
		}
	}
	switch {
	case len(relevant) == 0:
		return refused("no review of the production environment")
	case len(relevant) > 1:
		return refused("more than one review of the production environment")
	case relevant[0].State != "approved":
		return refused("the review is not an approval")
	case !w.enrolled(relevant[0].User):
		return refused("the reviewer is not an enrolled maintainer")
	case relevant[0].Comment != w.Comment:
		return refused("the approval comment names something else")
	}
	return nil
}

func (w Want) jobs(r Response) error {
	jobs, err := DecodeJobs(r, w.Run, w.Commit)
	if err != nil {
		return err
	}
	for _, name := range []string{"Prepare request", "Record approval"} {
		if !OneSucceeded(jobs, name) {
			return refused("the job " + name + " did not succeed exactly once")
		}
	}
	return nil
}

func OneSucceeded(jobs []Job, name string) bool {
	var found []Job
	for _, j := range jobs {
		if j.Name == name {
			found = append(found, j)
		}
	}
	return len(found) == 1 && found[0].Succeeded()
}
