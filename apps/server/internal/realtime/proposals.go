package realtime

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

const proposalChannel = "aboutme_proposal"

var errMalformedProposal = errors.New("realtime: malformed proposal notification")

func publishNotification(hub *Hub, n *pgconn.Notification) error {
	if n != nil && n.Channel == proposalChannel {
		change, err := parseProposalNotification(n.Payload)
		if err != nil {
			return err
		}
		hub.publishProposal(change)
		return nil
	}
	change, err := parseNotification(n)
	if err != nil {
		return err
	}
	hub.Publish(change)
	return nil
}

func parseProposalNotification(payload string) (Change, error) {
	if len(payload) > 512 {
		return Change{}, errMalformedProposal
	}
	fields, err := notificationFields([]byte(payload))
	if err != nil || len(fields) != 2 {
		return Change{}, errMalformedProposal
	}
	var v struct {
		AccountID uuid.UUID `json:"account_id"`
		ResumeID  uuid.UUID `json:"resume_id"`
		ProjectID uuid.UUID `json:"project_id"`
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(payload)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return Change{}, errMalformedProposal
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return Change{}, errMalformedProposal
	}
	if v.AccountID == uuid.Nil || (v.ResumeID == uuid.Nil) == (v.ProjectID == uuid.Nil) {
		return Change{}, errMalformedProposal
	}
	return Change{AccountID: v.AccountID, ResumeID: v.ResumeID, ProjectID: v.ProjectID, Proposals: true}, nil
}

func (h *Hub) publishProposal(c Change) {
	h.deliver(c, func(scope Scope, change Change) bool {
		return scope.AccountID != uuid.Nil && scope.AccountID == change.AccountID
	})
}
