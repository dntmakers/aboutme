package resumeapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestDecodePublishFeedbackEnabled(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]optionalBool{
		"": {}, `,"feedbackEnabled":true`: {Present: true, Value: true}, `,"feedbackEnabled":false`: {Present: true},
	} {
		got, err := decodePublish(strings.NewReader(`{` + publishFlags + value + `}`))
		if err != nil || got.FeedbackEnabled != want {
			t.Errorf("%q decoded to %+v error = %v, want %+v", value, got.FeedbackEnabled, err, want)
		}
	}
	for _, value := range []string{"null", `"true"`, "1"} {
		_, err := decodePublish(strings.NewReader(`{` + publishFlags + `,"feedbackEnabled":` + value + `}`))
		var shape *publishShapeError
		if !errors.As(err, &shape) || shape.Field != "feedbackEnabled" {
			t.Errorf("feedbackEnabled=%s error = %#v, want a shape error", value, err)
		}
	}
}

func TestMergeFeedbackEnabled(t *testing.T) {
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
		merged := mergePublishChoices(currentPublish{FeedbackEnabled: tc.stored}, publishInput{FeedbackEnabled: tc.input})
		if !equalOptional(merged.FeedbackEnabled, tc.want) {
			t.Errorf("%s: merged to %v, want %v", tc.name, merged.FeedbackEnabled, tc.want)
		}
	}
}

func TestMergeKeepsAssistantReviewAndFeedbackApart(t *testing.T) {
	t.Parallel()
	on := true
	stored := currentPublish{ReviewEnabled: true, FeedbackEnabled: &on}
	feedbackOff := mergePublishChoices(stored, publishInput{FeedbackEnabled: optionalBool{Present: true}})
	if !feedbackOff.ReviewEnabled || feedbackOff.FeedbackEnabled == nil || *feedbackOff.FeedbackEnabled {
		t.Errorf("feedback off merged to %+v", feedbackOff)
	}
	reviewOff := mergePublishChoices(stored, publishInput{ReviewEnabled: optionalBool{Present: true}})
	if reviewOff.ReviewEnabled || reviewOff.FeedbackEnabled == nil || !*reviewOff.FeedbackEnabled {
		t.Errorf("assistant review off merged to %+v", reviewOff)
	}
}

func TestPublishStoresAndReturnsFeedbackEnabled(t *testing.T) {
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
		{`{` + flags + `,"feedbackEnabled":true}`, "true"},
		{`{` + flags + `}`, "true"},
		{`{` + flags + `,"feedbackEnabled":false}`, "false"},
		{`{` + flags + `}`, "false"},
	} {
		key := uuid.NewString()
		response := h.mutationRequest(t, http.MethodPost, path+"/publish", strings.NewReader(step.body), revision, key)
		if response.status != http.StatusOK {
			t.Fatalf("publish %s = %d %s", step.body, response.status, response.body)
		}
		if got := feedbackEnabledOf(t, response.body); got != step.want {
			t.Fatalf("publish %s returned feedbackEnabled %s, want %s", step.body, got, step.want)
		}
		replay := h.mutationRequest(t, http.MethodPost, path+"/publish", strings.NewReader(step.body), revision, key)
		if replay.status != http.StatusOK || string(replay.body) != string(response.body) {
			t.Fatalf("replay = %d %s, want the first answer", replay.status, replay.body)
		}
		revision++
		if got := feedbackEnabledOf(t, h.request(t, http.MethodGet, path, nil, true, false).body); got != step.want {
			t.Fatalf("read after %s returned feedbackEnabled %s, want %s", step.body, got, step.want)
		}
	}
	list := h.request(t, http.MethodGet, apiResumePath, nil, true, false)
	var envelope struct {
		Data []map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(list.body, &envelope); err != nil || len(envelope.Data) != 1 || string(envelope.Data[0]["feedbackEnabled"]) != "false" {
		t.Fatalf("list = %s error = %v, want feedbackEnabled false", list.body, err)
	}
}

func feedbackEnabledOf(t *testing.T, body []byte) string {
	t.Helper()
	var envelope struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatal(err)
	}
	return string(envelope.Data["feedbackEnabled"])
}
