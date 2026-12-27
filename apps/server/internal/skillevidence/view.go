package skillevidence

import (
	"fmt"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/resume"
)

type State string

const (
	StateGitHub  State = "github"
	StateProject State = "project"
	StateNone    State = "none"
)

type Input struct {
	Resumes           []Resume
	Projects          []project.Project
	Evidence          map[uuid.UUID][]project.Evidence
	EvidenceAvailable bool
}

type View struct {
	AliasVersion      int          `json:"aliasVersion"`
	EvidenceAvailable bool         `json:"evidenceAvailable"`
	Truncated         bool         `json:"truncated"`
	ProjectCount      int          `json:"projectCount"`
	Resumes           []ResumeRef  `json:"resumes"`
	Projects          []ProjectRef `json:"projects"`
	Skills            []Skill      `json:"skills"`
}

type ResumeRef struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
	Lng   string    `json:"lng"`
}

type ProjectRef struct {
	ID                uuid.UUID   `json:"id"`
	Name              string      `json:"name"`
	ConfirmedEvidence int         `json:"confirmedEvidence"`
	ResumeIDs         []uuid.UUID `json:"resumeIds"`
}

type Skill struct {
	Key      string    `json:"key"`
	Name     string    `json:"name"`
	Evidence State     `json:"evidence"`
	Listings []Listing `json:"listings"`
	Matches  []Match   `json:"matches"`
}

type Listing struct {
	ResumeID uuid.UUID `json:"resumeId"`
	EntryID  string    `json:"entryId"`
	Name     string    `json:"name"`
}

type Match struct {
	ProjectID  uuid.UUID `json:"projectId"`
	Technology string    `json:"technology"`
}

func (a *Aliases) Build(in Input) (View, error) {
	skills, truncated := a.listed(in.Resumes)
	view := View{
		AliasVersion: a.version, EvidenceAvailable: in.EvidenceAvailable, Truncated: truncated,
		ProjectCount: len(in.Projects), Resumes: make([]ResumeRef, 0, len(in.Resumes)), Projects: []ProjectRef{}, Skills: skills,
	}
	links := make(map[uuid.UUID][]uuid.UUID)
	for _, item := range in.Resumes {
		view.Resumes = append(view.Resumes, ResumeRef{ID: item.ID, Title: item.Title, Lng: item.Lng})
		linked, err := resume.ProjectLinks(item.Document)
		if err != nil {
			return View{}, fmt.Errorf("skillevidence: stored project links: %w", err)
		}
		seen := make(map[uuid.UUID]bool, len(linked))
		for _, id := range linked {
			if !seen[id] {
				seen[id] = true
				links[id] = append(links[id], item.ID)
			}
		}
	}
	technologies := make([]map[string]string, len(in.Projects))
	for i, p := range in.Projects {
		technologies[i] = a.technologies(p.Technologies)
	}
	matched := make([]bool, len(in.Projects))
	confirmed := make([]int, len(in.Projects))
	if in.EvidenceAvailable {
		for i, p := range in.Projects {
			confirmed[i] = confirmedItems(in.Evidence[p.ID])
		}
	}
	for s := range skills {
		skill := &skills[s]
		skill.Evidence = StateNone
		for i, p := range in.Projects {
			item, ok := technologies[i][skill.Key]
			if !ok {
				continue
			}
			matched[i] = true
			skill.Matches = append(skill.Matches, Match{ProjectID: p.ID, Technology: item})
			switch {
			case confirmed[i] > 0:
				skill.Evidence = StateGitHub
			case skill.Evidence == StateNone:
				skill.Evidence = StateProject
			}
		}
	}
	for i, p := range in.Projects {
		if matched[i] {
			view.Projects = append(view.Projects, ProjectRef{
				ID: p.ID, Name: p.Text[p.DefaultLanguage].Name, ConfirmedEvidence: confirmed[i],
				ResumeIDs: append([]uuid.UUID{}, links[p.ID]...),
			})
		}
	}
	return view, nil
}

func (a *Aliases) technologies(items []string) map[string]string {
	first := make(map[string]string)
	for _, item := range items {
		for _, term := range a.Terms(item) {
			if _, ok := first[term.Key]; !ok {
				first[term.Key] = item
			}
		}
	}
	return first
}

func confirmedItems(items []project.Evidence) int {
	count := 0
	for _, item := range items {
		if item.Confirmed {
			count++
		}
	}
	return count
}
