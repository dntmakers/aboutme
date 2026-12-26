package evidence

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/approval"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type refusal struct {
	name   string
	alter  func(*world)
	want   error
	reason string
}

func (r refusal) check(t *testing.T) {
	t.Helper()
	t.Run(r.name, func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, shared)
		r.alter(w)
		w.refuses(r.want, r.reason)
	})
}

func (w *world) object(key string) object { return asObject(w.t, w.pages[key].body) }

func (w *world) first(key, list string) object {
	return asObject(w.t, asList(w.t, w.object(key)[list])[0])
}

func (w *world) reviews() []any { return asList(w.t, w.pages[historyKey()].body) }

func (w *world) review() object { return asObject(w.t, w.reviews()[0]) }

func (w *world) environment() object {
	return asObject(w.t, asList(w.t, w.review()["environments"])[0])
}

func clone(t *testing.T, v any) object {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out object
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func (w *world) onSecondRound(key string, alter func()) {
	served := 0
	w.pages[key].onServe = func() {
		if served++; served == 2 {
			alter()
		}
	}
}

func set(key, field string, value any) func(*world) {
	return func(w *world) { w.object(key)[field] = value }
}

func TestForRequest_RefusesAnotherApprovalRun(t *testing.T) {
	t.Parallel()
	later := func(field string, value any) func(*world) {
		return func(w *world) {
			w.onSecondRound(runKey(), func() { w.object(runKey())[field] = value })
		}
	}
	person := object{"id": 2002, "type": "User"}
	for _, r := range []refusal{
		{"rerun after the first look", later("run_attempt", 2), admission.ErrRefused, "run again"},
		{"another commit after the first look", later("head_sha", strings.Repeat("a", 40)), admission.ErrRefused, "another event, branch or commit"},
		{"failed after the first look", later("conclusion", "failure"), admission.ErrRefused, "did not succeed"},
		{"running again after the first look", later("status", "in_progress"), admission.ErrRefused, "did not succeed"},
		{"another run", later("id", 7), admission.ErrRefused, "another run"},
		{"another workflow", later("workflow_id", 9), admission.ErrRefused, "another run, workflow"},
		{"another repository", later("repository", object{"id": 5}), admission.ErrRefused, "repository"},
		{"fork", later("head_repository", object{"id": 5}), admission.ErrRefused, "repository"},
		{"pull request event", set(runKey(), "event", "pull_request"), admission.ErrRefused, "another event"},
		{"another branch", set(runKey(), "head_branch", "feat/x"), admission.ErrRefused, "another event, branch"},
		{"another commit", set(runKey(), "head_sha", strings.Repeat("b", 40)), admission.ErrRefused, "commit"},
		{"dispatcher is not enrolled", set(runKey(), "actor", person), admission.ErrRefused, "not an enrolled maintainer"},
		{"triggering actor is not enrolled", set(runKey(), "triggering_actor", person), admission.ErrRefused, "not an enrolled maintainer"},
		{"dispatcher is a bot", set(runKey(), "actor", object{"id": 1001, "type": "Bot"}), admission.ErrRefused, "not an enrolled maintainer"},
		{"no actor", func(w *world) { delete(w.object(runKey()), "actor") }, admission.ErrRefused, "not an enrolled maintainer"},
	} {
		r.check(t)
	}
}

func TestForRequest_RefusesTheReviewHistory(t *testing.T) {
	t.Parallel()
	add := func(alter func(w *world, copied object)) func(*world) {
		return func(w *world) {
			copied := clone(w.t, w.review())
			alter(w, copied)
			w.pages[historyKey()].body = append(w.reviews(), copied)
		}
	}
	environment := func(id any, name any) any { return []any{object{"id": id, "name": name}} }
	link := func(value string) func(*world) {
		return func(w *world) { w.pages[historyKey()].header = func(h http.Header) { h.Add("Link", value) } }
	}
	target := "https://api.github.com/repositories/1318874703/actions/runs/1/approvals?page="
	for _, r := range []refusal{
		{"no review", func(w *world) { w.pages[historyKey()].body = []any{} }, admission.ErrRefused, "no review"},
		{"rejected", func(w *world) { w.review()["state"] = "rejected" }, admission.ErrRefused, "not an approval"},
		{"pending", func(w *world) { w.review()["state"] = "pending" }, admission.ErrRefused, "not an approval"},
		{"rejected later", add(func(_ *world, c object) { c["state"] = "rejected" }), admission.ErrRefused, "more than one review"},
		{"the same approval twice", add(func(*world, object) {}), admission.ErrRefused, "more than one review"},
		{"second approval with another comment", add(func(_ *world, c object) { c["comment"] = "no" }), admission.ErrRefused, "more than one review"},
		{"reviewer is not enrolled", func(w *world) { w.review()["user"] = object{"id": 2002, "type": "User"} }, admission.ErrRefused, "the reviewer"},
		{"no reviewer", func(w *world) { w.review()["user"] = nil }, admission.ErrRefused, "the reviewer"},
		{"no environment", func(w *world) { w.review()["environments"] = []any{} }, admission.ErrRefused, "names no environment"},
		{"missing environments", func(w *world) { delete(w.review(), "environments") }, admission.ErrRefused, "names no environment"},
		{"right name with another ID", func(w *world) { w.environment()["id"] = 9 }, admission.ErrRefused, "ambiguous"},
		{"right ID with another name", func(w *world) { w.environment()["name"] = "Production" }, admission.ErrRefused, "ambiguous"},
		{"environment without an ID", func(w *world) { delete(w.environment(), "id") }, admission.ErrRefused, "ambiguous"},
		{"only another environment", func(w *world) {
			w.review()["environments"], w.review()["comment"] = environment(9, "staging"), "fine"
		}, admission.ErrRefused, "no review"},
		{"approval comment for another environment", add(func(_ *world, c object) { c["environments"] = environment(9, "staging") }), admission.ErrRefused, "another environment"},
		{"next page", link(`<` + target + `2>; rel="next"`), admission.ErrRefused, "another page"},
		{"last page beyond one", link(`<` + target + `2>; rel="last"`), admission.ErrRefused, "another page"},
		{"previous page", link(`<` + target + `1>; rel="prev"`), admission.ErrRefused, "another page"},
		{"last page without a number", link(`<https://api.github.com/x>; rel="last"`), admission.ErrRefused, "another page"},
		{"malformed pagination", link(`next`), admission.ErrRefused, "malformed pagination"},
		{"full page", func(w *world) {
			staging := object{"environments": environment(9, "staging"), "state": "approved", "user": object{"id": 1001, "type": "User"}, "comment": "x"}
			for range 29 {
				w.pages[historyKey()].body = append(w.reviews(), staging)
			}
		}, admission.ErrRefused, "may have another page"},
		{"truncated", func(w *world) { w.pages[historyKey()].raw = `[{"state":"approved"` }, admission.ErrUnavailable, "unknown response shape"},
		{"another shape", func(w *world) { w.pages[historyKey()].body = object{"reviews": []any{}} }, admission.ErrUnavailable, "unknown response shape"},
		{"rejected in the final round only", func(w *world) {
			w.onSecondRound(historyKey(), func() { w.review()["state"] = "rejected" })
		}, admission.ErrRefused, "not an approval"},
	} {
		r.check(t)
	}
}

func TestForRequest_AcceptsAReviewOfAnotherEnvironment(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	w.pages[historyKey()].body = append(w.reviews(), object{
		"environments": []any{object{"id": 9, "name": "staging"}}, "state": "rejected", "user": object{"id": 7, "type": "User"}, "comment": "no",
	})
	if _, err := w.evidence(); err != nil {
		t.Error(err)
	}
}

func TestForRequest_BindsTheCommentToTheWholeRequest(t *testing.T) {
	t.Parallel()
	for name, alter := range map[string]func(string) string{
		"another tag":    func(s string) string { return strings.Replace(s, "v1.2.3", "v1.2.4", 1) },
		"another run":    func(s string) string { return strings.Replace(s, "run 4", "run 5", 1) },
		"another mode":   func(s string) string { return strings.Replace(s, "deploy", "activate", 1) },
		"another hash":   func(s string) string { return s[:len(s)-1] + "g" },
		"trailing space": func(s string) string { return s + " " },
		"upper case":     strings.ToUpper,
	} {
		refusal{name, func(w *world) {
			comment, ok := w.review()["comment"].(string)
			if !ok {
				w.t.Fatal("comment")
			}
			w.review()["comment"] = alter(comment)
		}, admission.ErrRefused, "the approval comment"}.check(t)
	}
	for name, alter := range map[string]func(*protocol.Request){
		"nonce":          func(r *protocol.Request) { r.Nonce = sum("another") },
		"expected state": func(r *protocol.Request) { r.ExpectedState = sum("another") },
		"generation":     func(r *protocol.Request) { r.Generation = 2 },
		"image":          func(r *protocol.Request) { r.Images.Web.AMD64Digest = sum("another") },
	} {
		refusal{"substituted " + name, func(w *world) { alter(&w.request) }, admission.ErrRefused, "the approval comment"}.check(t)
	}
}

func TestForRequest_RefusesTheApprovalJobs(t *testing.T) {
	t.Parallel()
	jobs := func(w *world) []any { return asList(w.t, w.object(jobsKey())["jobs"]) }
	for _, r := range []refusal{
		{"skipped approval job", func(w *world) { asObject(w.t, jobs(w)[1])["conclusion"] = "skipped" }, admission.ErrRefused, "Record approval"},
		{"renamed preparation", func(w *world) { asObject(w.t, jobs(w)[0])["name"] = "Prepare" }, admission.ErrRefused, "Prepare request"},
		{"duplicate job", func(w *world) {
			w.object(jobsKey())["jobs"], w.object(jobsKey())["total_count"] = append(jobs(w), jobs(w)[1]), 3
		}, admission.ErrRefused, "Record approval"},
		{"job of another attempt", func(w *world) { asObject(w.t, jobs(w)[0])["run_attempt"] = 2 }, admission.ErrRefused, "another run, attempt"},
		{"job of another commit", func(w *world) { asObject(w.t, jobs(w)[0])["head_sha"] = strings.Repeat("c", 40) }, admission.ErrRefused, "commit"},
		{"fewer jobs than counted", set(jobsKey(), "total_count", 3), admission.ErrUnavailable, "not complete"},
		{"no count", func(w *world) { delete(w.object(jobsKey()), "total_count") }, admission.ErrUnavailable, "not complete"},
	} {
		r.check(t)
	}
}

func TestForRequest_WaitsAMinuteAfterTheFirstLook(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	w.advance(300 * time.Millisecond)
	unavailable := func(requests int, reason string) {
		t.Helper()
		if _, err := w.source.ForRequest(t.Context(), w.request); !errors.Is(err, admission.ErrUnavailable) || !strings.Contains(err.Error(), reason) {
			t.Fatalf("error = %v, want %q", err, reason)
		}
		if n := len(w.requests()); n != requests {
			t.Fatalf("%d requests, want %d", n, requests)
		}
	}
	unavailable(1, "less than a minute")
	w.advance(60 * time.Second)
	unavailable(1, "less than a minute")
	w.open()
	w.advance(700 * time.Millisecond)
	if _, err := w.source.ForRequest(t.Context(), w.request); err != nil {
		t.Fatalf("a later process did not use the stored observation: %v", err)
	}
	if n := len(w.requests()); n != 14 {
		t.Errorf("%d requests, want 14", n)
	}
	if _, err := w.source.ForRequest(t.Context(), w.request); err != nil {
		t.Errorf("a repeated round for the same observation waited again: %v", err)
	}
}

func TestForRequest_StartsTheWaitAgainWithoutTheObservation(t *testing.T) {
	t.Parallel()
	path := filepath.Join(DefaultDir, observationName)
	for name, lose := range map[string]func(*world){
		"missing":         func(w *world) { mustRemove(w, path) },
		"damaged":         func(w *world) { w.files.Put(path, []byte("{"), 0o600) },
		"another run":     func(w *world) { rewrite(w, path, `"run_id":41314873657`, `"run_id":7`) },
		"clock went back": func(w *world) { w.advance(-time.Hour) },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, shared)
			if _, err := w.source.ForRequest(t.Context(), w.request); !errors.Is(err, admission.ErrUnavailable) {
				t.Fatal(err)
			}
			w.advance(61 * time.Second)
			lose(w)
			if _, err := w.source.ForRequest(t.Context(), w.request); err == nil || !strings.Contains(err.Error(), "less than a minute") {
				t.Fatalf("error = %v", err)
			}
			w.advance(61 * time.Second)
			if _, err := w.source.ForRequest(t.Context(), w.request); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func mustRemove(w *world, path string) {
	if err := w.files.Remove(path); err != nil {
		w.t.Fatal(err)
	}
}

func rewrite(w *world, path, old, new string) {
	raw, found := w.files.Get(path)
	if !found || !strings.Contains(string(raw), old) {
		w.t.Fatalf("%s has no %s", path, old)
	}
	w.files.Put(path, []byte(strings.Replace(string(raw), old, new, 1)), 0o600)
}

func TestForRequest_RefusesARunWhoseCommitChangedAfterTheFirstLook(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	w.object(runKey())["head_sha"] = strings.Repeat("d", 40)
	w.onSecondRound(runKey(), func() { w.object(runKey())["head_sha"] = w.remote.main })
	w.refuses(admission.ErrRefused, "changed after it was first seen")
}

func TestForRequest_NeverWaitsForARunThatDidNotSucceed(t *testing.T) {
	t.Parallel()
	for name, alter := range map[string]func(object){
		"failure":        func(o object) { o["conclusion"] = "failure" },
		"stopped":        func(o object) { o["conclusion"] = stopped },
		"second attempt": func(o object) { o["run_attempt"] = 2 },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, shared)
			alter(w.object(runKey()))
			for range 3 {
				if _, err := w.source.ForRequest(t.Context(), w.request); !errors.Is(err, admission.ErrRefused) {
					t.Fatalf("error = %v", err)
				}
				w.advance(2 * time.Minute)
				w.object(runKey())["conclusion"], w.object(runKey())["run_attempt"] = "success", 1
			}
			if n := len(w.requests()); n != 1 {
				t.Errorf("%d requests, want 1", n)
			}
		})
	}
	w := newWorld(t, shared)
	w.object(runKey())["status"], w.object(runKey())["conclusion"] = "waiting", nil
	if _, err := w.source.ForRequest(t.Context(), w.request); !errors.Is(err, admission.ErrUnavailable) || !strings.Contains(err.Error(), "not finished") {
		t.Errorf("an unfinished run: %v", err)
	}
	if _, found := w.files.Get(filepath.Join(DefaultDir, observationName)); found {
		t.Error("an unfinished run was recorded as terminal")
	}
}

func TestForRequest_RefusesOldFutureAndMissingDates(t *testing.T) {
	t.Parallel()
	date := func(offset time.Duration) func(*world, http.Header) {
		return func(w *world, h http.Header) { h.Set("Date", w.now.Add(offset).Format(http.TimeFormat)) }
	}
	cases := []struct {
		name   string
		alter  func(*world, http.Header)
		reason string
	}{
		{"missing", func(_ *world, h http.Header) { h["Date"] = nil }, "no single Date"},
		{"repeated", func(w *world, h http.Header) { h.Add("Date", w.now.Format(http.TimeFormat)) }, "no single Date"},
		{"malformed", func(w *world, h http.Header) { h.Set("Date", w.now.Format(time.RFC3339)) }, "malformed Date"},
		{"another zone", func(_ *world, h http.Header) { h.Set("Date", "Sat, 26 Dec 2026 03:01:01 +0000") }, "malformed Date"},
		{"old", date(-61 * time.Second), "too old"},
		{"future", date(6 * time.Second), "in the future"},
		{"high Age", func(_ *world, h http.Header) { h.Set("Age", "61") }, "Age"},
		{"malformed Age", func(_ *world, h http.Header) { h.Set("Age", "-1") }, "Age"},
		{"repeated Age", func(_ *world, h http.Header) { h["Age"] = []string{"1", "1"} }, "Age"},
	}
	for _, key := range []func(*world) string{
		func(*world) string { return historyKey() }, func(*world) string { return releaseKey() },
		func(w *world) string { return w.ciKey(w.remote.source) }, func(w *world) string { return w.pubKey() },
	} {
		for _, tc := range cases {
			refusal{tc.name, func(w *world) {
				w.pages[key(w)].header = func(h http.Header) { tc.alter(w, h) }
			}, admission.ErrUnavailable, tc.reason}.check(t)
		}
	}
	for name, offset := range map[string]time.Duration{"a minute old": -60 * time.Second, "five seconds ahead": 5 * time.Second} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, shared)
			w.pages[historyKey()].header = func(h http.Header) { date(offset)(w, h); h.Set("Age", "60") }
			if _, err := w.evidence(); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestForRequest_NeedsASynchronizedClock(t *testing.T) {
	t.Parallel()
	for name, synced := range map[string]func() (bool, error){
		"not synchronized": func() (bool, error) { return false, nil },
		"unknown":          func() (bool, error) { return true, errors.New("no answer") },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, shared)
			w.synced = synced
			if _, err := w.source.ForRequest(t.Context(), w.request); !errors.Is(err, admission.ErrUnavailable) || len(w.requests()) != 0 {
				t.Errorf("error = %v after %v", err, w.requests())
			}
		})
	}
	w := newWorld(t, shared)
	w.overSSH()
	calls := 0
	w.synced = func() (bool, error) { calls++; return calls < 2, nil }
	w.refuses(admission.ErrUnavailable, "not synchronized")
	w.source.clockSynced = nil
	if _, err := w.source.ForRequest(t.Context(), w.request); !errors.Is(err, admission.ErrUnavailable) {
		t.Errorf("no clock source: %v", err)
	}
}

func TestForRequest_RefusesAnAuthorizationThatThePolicyDoesNotEnroll(t *testing.T) {
	t.Parallel()
	policy := func(alter func(*protocol.Policy)) func(*world) {
		return func(w *world) { alter(&w.policy); w.open() }
	}
	for _, r := range []refusal{
		{"no environment", policy(func(p *protocol.Policy) { p.EnvironmentID = nil }), admission.ErrRefused, "enrolls no approval"},
		{"no workflow", policy(func(p *protocol.Policy) { p.ApprovalWorkflowID = nil }), admission.ErrRefused, "enrolls no approval"},
		{"no maintainer", policy(func(p *protocol.Policy) { p.MaintainerIDs = nil }), admission.ErrRefused, "enrolls no approval"},
		{"another environment", policy(func(p *protocol.Policy) { p.EnvironmentID = id(9) }), admission.ErrRefused, "names another workflow, environment"},
		{"another workflow", policy(func(p *protocol.Policy) { p.ApprovalWorkflowID = id(9) }), admission.ErrRefused, "names another workflow"},
		{"no CI workflow", policy(func(p *protocol.Policy) { p.CIWorkflowID = nil }), admission.ErrRefused, "names no CI"},
		{"no publication workflow", policy(func(p *protocol.Policy) { p.ReleaseWorkflowID = nil }), admission.ErrRefused, "names no CI or publication"},
		{"another repository", func(w *world) { w.request.RepositoryID = 5 }, admission.ErrRefused, "not valid for this repository"},
		{"below the automatic floor", func(w *world) {
			w.policy.Floor.Tag, w.request.Publication = "v1.2.4", nil
		}, admission.ErrRefused, "automatic floor"},
		{"without a floor", func(w *world) {
			w.policy.Floor, w.request.Publication = nil, nil
			w.open()
		}, admission.ErrRefused, "automatic floor"},
		{"activation", func(w *world) { w.request.Mode = protocol.ModeActivate }, admission.ErrRefused, "GitHub may only deploy"},
		{"rollback", func(w *world) {
			hash := sum("record")
			w.request.Mode, w.request.Compatibility.RollbackEvidenceHash = protocol.ModeRollback, &hash
		}, admission.ErrRefused, "GitHub may only deploy"},
	} {
		t.Run(r.name, func(t *testing.T) {
			w := newWorld(t, shared)
			r.alter(w)
			if _, err := w.source.ForRequest(t.Context(), w.request); !errors.Is(err, r.want) || !strings.Contains(err.Error(), r.reason) || len(w.requests()) != 0 {
				t.Errorf("error = %v after %v, want %q without a request", err, w.requests(), r.reason)
			}
		})
	}
}

func TestComment_HasTheReviewedForm(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	hash, err := protocol.HashOf(w.request)
	if err != nil {
		t.Fatal(err)
	}
	got, err := approval.Comment(w.request)
	if want := "approve production deploy v1.2.3 run 41314873657 attempt 1 " + string(hash); err != nil || got != want {
		t.Errorf("Comment() = %q, %v, want %q", got, err, want)
	}
}
