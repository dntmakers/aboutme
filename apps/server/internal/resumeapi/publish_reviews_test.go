package resumeapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestDecodePublishReviewsEnabled(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]optionalBool{
		"": {}, `,"reviewsEnabled":true`: {Present: true, Value: true}, `,"reviewsEnabled":false`: {Present: true},
	} {
		got, err := decodePublish(strings.NewReader(`{` + publishFlags + value + `}`))
		if err != nil || got.ReviewsEnabled != want {
			t.Errorf("%q decoded to %+v error = %v, want %+v", value, got.ReviewsEnabled, err, want)
		}
	}
	for _, value := range []string{"null", `"true"`, "1"} {
		_, err := decodePublish(strings.NewReader(`{` + publishFlags + `,"reviewsEnabled":` + value + `}`))
		var shape *publishShapeError
		if !errors.As(err, &shape) || shape.Field != "reviewsEnabled" {
			t.Errorf("reviewsEnabled=%s error = %#v, want a shape error", value, err)
		}
	}
}

func TestMergeReviewsEnabled(t *testing.T) {
	t.Parallel()
	on, off := true, false
	for _, tc := range []struct {
		name   string
		stored *bool
		input  optionalBool
		want   *bool
	}{
		{"omitted keeps null", nil, optionalBool{}, nil},
		{"omitted keeps true", &on, optionalBool{}, &on},
		{"omitted keeps false", &off, optionalBool{}, &off},
		{"false on null is stored", nil, optionalBool{Present: true}, &off},
		{"true on null", nil, optionalBool{Present: true, Value: true}, &on},
		{"false on true", &on, optionalBool{Present: true}, &off},
	} {
		merged := mergePublishChoices(currentPublish{ReviewsEnabled: tc.stored}, publishInput{ReviewsEnabled: tc.input})
		if !equalOptional(merged.ReviewsEnabled, tc.want) {
			t.Errorf("%s: merged to %v, want %v", tc.name, merged.ReviewsEnabled, tc.want)
		}
	}
}

func TestMergeKeepsAssistantReviewAndFeedbackApart(t *testing.T) {
	t.Parallel()
	on := true
	stored := currentPublish{ReviewEnabled: true, ReviewsEnabled: &on}
	feedbackOff := mergePublishChoices(stored, publishInput{ReviewsEnabled: optionalBool{Present: true}})
	if !feedbackOff.ReviewEnabled || feedbackOff.ReviewsEnabled == nil || *feedbackOff.ReviewsEnabled {
		t.Errorf("feedback off merged to %+v", feedbackOff)
	}
	reviewOff := mergePublishChoices(stored, publishInput{ReviewEnabled: optionalBool{Present: true}})
	if reviewOff.ReviewEnabled || reviewOff.ReviewsEnabled == nil || !*reviewOff.ReviewsEnabled {
		t.Errorf("assistant review off merged to %+v", reviewOff)
	}
}

func TestPublishStoresAndReturnsReviewsEnabled(t *testing.T) {
	h := newResumeAPITestHarness(t)
	created, err := h.resumes.Create(h.ctx, h.userID, "Published", publishCompleteDocument(t))
	if err != nil {
		t.Fatal(err)
	}
	slug := "reviews-" + uuid.NewString()[:8]
	path := apiResumePath + "/" + created.ID.String()
	const flags = `"live":true,"downloadEnabled":true,"seoGeoEnabled":false`
	revision := created.Revision
	for _, step := range []struct{ body, want string }{
		{`{"slug":"` + slug + `",` + flags + `}`, "null"},
		{`{` + flags + `,"reviewsEnabled":true}`, "true"},
		{`{` + flags + `}`, "true"},
		{`{` + flags + `,"reviewsEnabled":false}`, "false"},
		{`{` + flags + `}`, "false"},
	} {
		key := uuid.NewString()
		response := h.mutationRequest(t, http.MethodPost, path+"/publish", strings.NewReader(step.body), revision, key)
		if response.status != http.StatusOK {
			t.Fatalf("publish %s = %d %s", step.body, response.status, response.body)
		}
		if got := reviewsEnabledOf(t, response.body); got != step.want {
			t.Fatalf("publish %s returned reviewsEnabled %s, want %s", step.body, got, step.want)
		}
		replay := h.mutationRequest(t, http.MethodPost, path+"/publish", strings.NewReader(step.body), revision, key)
		if replay.status != http.StatusOK || string(replay.body) != string(response.body) {
			t.Fatalf("replay = %d %s, want the first answer", replay.status, replay.body)
		}
		revision++
		if got := reviewsEnabledOf(t, h.request(t, http.MethodGet, path, nil, true, false).body); got != step.want {
			t.Fatalf("read after %s returned reviewsEnabled %s, want %s", step.body, got, step.want)
		}
	}
	list := h.request(t, http.MethodGet, apiResumePath, nil, true, false)
	var envelope struct {
		Data []map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(list.body, &envelope); err != nil || len(envelope.Data) != 1 || string(envelope.Data[0]["reviewsEnabled"]) != "false" {
		t.Fatalf("list = %s error = %v, want reviewsEnabled false", list.body, err)
	}
}

func reviewsEnabledOf(t *testing.T, body []byte) string {
	t.Helper()
	var envelope struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatal(err)
	}
	return string(envelope.Data["reviewsEnabled"])
}
