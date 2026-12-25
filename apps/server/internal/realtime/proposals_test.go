package realtime

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

var projectA = uuid.MustParse("44444444-4444-4444-8444-444444444444")

func TestParseProposalNotificationIsClosed(t *testing.T) {
	t.Parallel()
	valid := `{"account_id":"` + accountA.String() + `","resume_id":"` + resumeA.String() + `"}`
	got, err := parseProposalNotification(valid)
	if err != nil || got != (Change{AccountID: accountA, ResumeID: resumeA, Proposals: true}) {
		t.Fatalf("parse = %+v, %v", got, err)
	}
	project := `{"account_id":"` + accountA.String() + `","project_id":"` + projectA.String() + `"}`
	got, err = parseProposalNotification(project)
	if err != nil || got != (Change{AccountID: accountA, ProjectID: projectA, Proposals: true}) {
		t.Fatalf("parse = %+v, %v", got, err)
	}
	for _, payload := range []string{
		`{"account_id":"` + accountA.String() + `","project_id":null}`,
		`{"account_id":"` + accountA.String() + `","project_id":"00000000-0000-0000-0000-000000000000"}`,
		project[:len(project)-1] + `,"resume_id":"` + resumeA.String() + `"}`,
		`{"resume_id":"` + resumeA.String() + `","project_id":"` + projectA.String() + `"}`,
		`{}`,
		`{"account_id":"` + accountA.String() + `"}`,
		`{"account_id":"` + accountA.String() + `","resume_id":null}`,
		`{"account_id":"00000000-0000-0000-0000-000000000000","resume_id":"` + resumeA.String() + `"}`,
		valid[:len(valid)-1] + `,"value":"x"}`,
		valid[:len(valid)-1] + `,"resume_id":"` + resumeA.String() + `"}`,
		valid + valid,
	} {
		if _, err := parseProposalNotification(payload); err == nil {
			t.Errorf("accepted %s", payload)
		}
	}
}

func TestProposalNotificationReachesOnlyTheOwnersAccountStream(t *testing.T) {
	t.Parallel()
	hub, err := NewHub(Config{AdmitFD: func() bool { return true }})
	if err != nil {
		t.Fatal(err)
	}
	hub.SetAvailable(true)
	t.Cleanup(hub.Close)
	owner, err := hub.Subscribe(Scope{AccountID: accountA, IP: "192.0.2.1"})
	if err != nil {
		t.Fatal(err)
	}
	public, err := hub.Subscribe(Scope{ResumeID: resumeA, IP: "192.0.2.2"})
	if err != nil {
		t.Fatal(err)
	}
	err = publishNotification(hub, &pgconn.Notification{
		Channel: proposalChannel,
		Payload: `{"account_id":"` + accountA.String() + `","resume_id":"` + resumeA.String() + `"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case change := <-owner.Events:
		if !change.Proposals || change.ResumeID != resumeA {
			t.Fatalf("owner change = %+v", change)
		}
	default:
		t.Fatal("the owner stream received nothing")
	}
	if err = publishNotification(hub, &pgconn.Notification{
		Channel: proposalChannel,
		Payload: `{"account_id":"` + accountA.String() + `","project_id":"` + projectA.String() + `"}`,
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case change := <-owner.Events:
		if !change.Proposals || change.ProjectID != projectA || change.ResumeID != uuid.Nil {
			t.Fatalf("owner change = %+v", change)
		}
	default:
		t.Fatal("the owner stream received no project frame")
	}
	select {
	case change := <-public.Events:
		t.Fatalf("a public stream received %+v", change)
	default:
	}
}
