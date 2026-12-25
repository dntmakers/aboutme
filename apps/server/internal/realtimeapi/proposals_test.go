package realtimeapi

import (
	"net/http"
	"testing"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/realtime"
)

func TestOwnerStreamSendsTheProposalFrame(t *testing.T) {
	for _, tc := range []struct {
		name   string
		review bool
		want   string
	}{
		{"review on", true, "event: proposals\ndata: {\"version\":1,\"resume_id\":\"22222222-2222-4222-8222-222222222222\"}\n\n"},
		{"review off", false, "event: revision\nid: 22222222-2222-4222-8222-222222222222:7\ndata: {\"version\":1,\"resume_id\":\"22222222-2222-4222-8222-222222222222\",\"revision\":\"7\",\"deleted\":false}\n\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service, hub, data, _ := streamFixture(t)
			service.dependencies.ChangeReview = tc.review
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				service.owner(w, r.WithContext(auth.ContextWithSession(r.Context(), data.session)))
			})
			response, reader := openStream(t, handler, "/api/v1/events")
			defer func() {
				if err := response.Body.Close(); err != nil {
					t.Errorf("close owner stream: %v", err)
				}
			}()
			hub.Publish(realtime.Change{AccountID: testOwner, ResumeID: testResume, Proposals: true})
			if !tc.review {
				hub.Publish(realtime.Change{AccountID: testOwner, ResumeID: testResume, Revision: 7})
			}
			if frame := readFrame(t, reader); frame != tc.want {
				t.Fatalf("frame = %q, want %q", frame, tc.want)
			}
		})
	}
}
