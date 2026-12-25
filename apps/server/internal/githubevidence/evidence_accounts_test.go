package githubevidence

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/google/uuid"
)

func TestEvidenceWrites_AnotherAccountsProjectIsNotFoundAndUnchanged(t *testing.T) {
	eh := newEvidenceHarness(t)
	requireOutcome(t, eh.connect(eh.raw, eh.session), outcomeConnected)
	eh.seedEvidence(2)
	ids, revision, before := eh.storedIDs(), eh.revision(), eh.stored()
	_, otherRaw, otherSession := eh.newAccount()
	requireOutcome(t, eh.connect(otherRaw, otherSession), outcomeConnected)
	reads := len(eh.gh.readCalls())

	for _, write := range []struct{ method, suffix, body string }{
		{http.MethodPost, "", pullRequestLink},
		{http.MethodPut, "/order", orderBody(ids[1], ids[0])},
		{http.MethodDelete, "/" + ids[0], ""},
		{http.MethodPost, "/" + ids[0] + "/recheck", ""},
	} {
		call := eh.as(write.method, eh.path(write.suffix))
		call.cookies, call.csrf = []*http.Cookie{sessionCookie(otherRaw)}, csrfFor(otherSession)
		call.body = write.body
		call.header = http.Header{"Idempotency-Key": {uuid.NewString()}, "If-Match": {`"r1"`}}
		if write.body != "" {
			call.header.Set("Content-Type", "application/json")
		}
		requireError(t, eh.do(call), http.StatusNotFound, "project_not_found")
	}

	if eh.revision() != revision || !reflect.DeepEqual(eh.stored(), before) {
		t.Fatalf("another account changed the project: revision %d, evidence %+v", eh.revision(), eh.stored())
	}
	if calls := eh.gh.readCalls(); len(calls) != reads {
		t.Fatalf("another account's writes read GitHub: %v", calls[reads:])
	}
}
