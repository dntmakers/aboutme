package evidence

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	observer "danny.vn/aboutme/deploy/observer/evidence"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestForRequest_RefusesTheRelease(t *testing.T) {
	t.Parallel()
	assets := func(w *world) []any { return asList(w.t, w.object(releaseKey())["assets"]) }
	digestAsset := func(w *world) object {
		for _, a := range assets(w) {
			if asset := asObject(w.t, a); asset["name"] == digestsAsset {
				return asset
			}
		}
		w.t.Fatal("no digests.txt")
		return nil
	}
	line := func(old, new string) func(*world) {
		return func(w *world) {
			raw := strings.Replace(w.pages[digestsKey()].raw, old, new, 1)
			w.pages[digestsKey()].raw = raw
			digestAsset(w)["digest"] = nil
			w.request.Publication.DigestsAssetHash = sum(raw)
			w.approve()
		}
	}
	for _, r := range []refusal{
		{"no release", func(w *world) { delete(w.pages, releaseKey()) }, admission.ErrRefused, "GitHub has no /releases/tags"},
		{"draft", set(releaseKey(), "draft", true), admission.ErrRefused, "not published"},
		{"prerelease", set(releaseKey(), "prerelease", true), admission.ErrRefused, "not published"},
		{"no draft field", func(w *world) { delete(w.object(releaseKey()), "draft") }, admission.ErrRefused, "no usable identity"},
		{"no ID", func(w *world) { delete(w.object(releaseKey()), "id") }, admission.ErrRefused, "no usable identity"},
		{"another tag", set(releaseKey(), "tag_name", "v1.2.4"), admission.ErrRefused, "no usable identity"},
		{"another release ID", set(releaseKey(), "id", 9), admission.ErrRefused, "differs from the verified release"},
		{"no digest list", func(w *world) { digestAsset(w)["name"] = "digests.md" }, admission.ErrRefused, "no single digests.txt"},
		{"two digest lists", func(w *world) {
			w.object(releaseKey())["assets"] = append(assets(w), digestAsset(w))
		}, admission.ErrRefused, "no single digests.txt"},
		{"unfinished upload", func(w *world) { digestAsset(w)["state"] = "open" }, admission.ErrRefused, "not uploaded"},
		{"digest list differs from GitHub's digest", func(w *world) { digestAsset(w)["digest"] = sum("x") }, admission.ErrRefused, "differs from the digest"},
		{"replaced digest list", func(w *world) {
			digestAsset(w)["digest"] = nil
			w.request.Publication.DigestsAssetHash = sum("x")
			w.approve()
		}, admission.ErrRefused, "differs from the verified release"},
		{"digest list is gone", func(w *world) { delete(w.pages, digestsKey()) }, admission.ErrUnavailable, "release asset answered 404"},
		{"digest list of another owner", line("ghcr.io/dntmakers/aboutme-web", "ghcr.io/dannyota/aboutme-web"), admission.ErrRefused, "unexpected line"},
		{"digest list with another platform", line("linux/arm64\n", "linux/riscv64\n"), admission.ErrRefused, "unexpected line"},
		{"digest list with a blank line", line("\n", "\n\n"), admission.ErrRefused, "unexpected line"},
		{"digest list without an end", func(w *world) {
			line(w.pages[digestsKey()].raw, strings.TrimSuffix(w.pages[digestsKey()].raw, "\n"))(w)
		}, admission.ErrRefused, "is malformed"},
		{"digest list with an entry twice", func(w *world) {
			first, _, _ := strings.Cut(w.pages[digestsKey()].raw, "\n")
			line("", first+"\n")(w)
		}, admission.ErrRefused, "unexpected entry"},
		{"digest list without an image", func(w *world) {
			first, _, _ := strings.Cut(w.pages[digestsKey()].raw, "\n")
			line(first+"\n", "")(w)
		}, admission.ErrRefused, "lacks an entry for server"},
		{"digest list with another image", func(w *world) {
			line(string(w.images.digests["web amd64"]), string(sum("x")))(w)
		}, admission.ErrRefused, "differs from digests.txt"},
	} {
		r.check(t)
	}
}

func TestForRequest_RefusesThePublication(t *testing.T) {
	t.Parallel()
	run := func(field string, value any) func(*world) {
		return func(w *world) { w.first(w.pubKey(), "workflow_runs")[field] = value }
	}
	jobs := func(w *world) []any { return asList(w.t, w.object(pubJobsKey())["jobs"]) }
	job := func(w *world, name string) object {
		for _, j := range jobs(w) {
			if found := asObject(w.t, j); found["name"] == name {
				return found
			}
		}
		w.t.Fatalf("no job %s", name)
		return nil
	}
	result := func(name string, conclusion any) func(*world) {
		return func(w *world) { job(w, name)["conclusion"] = conclusion }
	}
	both := func(changes ...func(*world)) func(*world) {
		return func(w *world) {
			for _, alter := range changes {
				alter(w)
			}
		}
	}
	addRun := func(alter func(object)) func(*world) {
		return func(w *world) {
			copied := clone(w.t, w.first(w.pubKey(), "workflow_runs"))
			alter(copied)
			list := w.object(w.pubKey())
			list["workflow_runs"], list["total_count"] = append(asList(w.t, list["workflow_runs"]), copied), 2
		}
	}
	cases := []refusal{
		{"no run", func(w *world) {
			w.object(w.pubKey())["workflow_runs"], w.object(w.pubKey())["total_count"] = []any{}, 0
		}, admission.ErrRefused, "no publication run"},
		{"run for another tag", run("head_branch", "v1.2.2"), admission.ErrRefused, "no publication run"},
		{"run for another commit", run("head_sha", strings.Repeat("a", 40)), admission.ErrRefused, "no publication run"},
		{"run of another workflow", run("workflow_id", 9), admission.ErrRefused, "no publication run"},
		{"run of another event", run("event", "workflow_dispatch"), admission.ErrRefused, "no publication run"},
		{"run of a fork", run("head_repository", object{"id": 5}), admission.ErrRefused, "no publication run"},
		{"rerun", run("run_attempt", 2), admission.ErrRefused, "run again"},
		{"newer failed run", addRun(func(o object) { o["id"], o["run_attempt"] = 48195037020, 2 }), admission.ErrRefused, "run again"},
		{"still running", run("status", "in_progress"), admission.ErrUnavailable, "not finished"},
		{"stopped", run("conclusion", stopped), admission.ErrRefused, "not explained by its jobs"},
		{"failure without a failed observer", run("conclusion", "failure"), admission.ErrRefused, "not explained by its jobs"},
		{"success with a failed observer", result(observerJob, "failure"), admission.ErrRefused, "not explained by its jobs"},
		{"stopped observer", both(run("conclusion", "failure"), result(observerJob, stopped)), admission.ErrRefused, "not explained by its jobs"},
		{"another job failed", both(run("conclusion", "failure"), result("Prepare Trivy database", "failure")), admission.ErrRefused, "the job Prepare Trivy database"},
		{"two observer jobs", func(w *world) { job(w, "Prepare Trivy database")["name"] = observerJob }, admission.ErrRefused, "not explained by its jobs"},
		{"incomplete run list", func(w *world) { w.object(w.pubKey())["total_count"] = 2 }, admission.ErrUnavailable, "run list is not complete"},
	}
	for _, name := range requiredJobs() {
		cases = append(cases,
			refusal{name + " skipped", result(name, "skipped"), admission.ErrRefused, "the job " + name + " did not"},
			refusal{name + " missing", func(w *world) { job(w, name)["name"] = "Another job" }, admission.ErrRefused, "the job " + name + " did not"},
			refusal{name + " twice", func(w *world) { job(w, "Prepare Trivy database")["name"] = name }, admission.ErrRefused, "the job " + name + " did not"},
		)
	}
	for _, r := range cases {
		r.check(t)
	}
}

func TestForRequest_RefusesTheRecordedJobNamesOfAnOlderRelease(t *testing.T) {
	t.Parallel()
	refusal{"older names", func(w *world) {
		w.pages[pubJobsKey()].body = recorded(w.t, "publication-jobs.json")
		for _, j := range asList(w.t, w.object(pubJobsKey())["jobs"]) {
			asObject(w.t, j)["head_sha"] = w.remote.source
		}
	}, admission.ErrRefused, "the job Index server"}.check(t)
}

func TestForRequest_KeepsTheObserverWhenOnlyItsJobFailed(t *testing.T) {
	t.Parallel()
	w := newWorld(t, shared)
	w.first(w.pubKey(), "workflow_runs")["conclusion"] = "failure"
	for _, j := range asList(t, w.object(pubJobsKey())["jobs"]) {
		if job := asObject(t, j); job["name"] == observerJob {
			job["conclusion"] = "failure"
		}
	}
	lines := strings.SplitAfter(w.images.digestList(), "\n")
	w.pages[digestsKey()].raw = strings.Join(lines[:9], "")
	for _, a := range asList(t, w.object(releaseKey())["assets"]) {
		asObject(t, a)["digest"] = nil
	}
	delete(w.images.image("observer").manifests, string(releaseTag)+"-amd64")
	installed := protocol.ObserverState{Tag: "v1.2.2", SourceCommit: w.remote.main, Digest: sum("installed")}
	w.request.Observer = protocol.Observer{Action: protocol.ObserverKeep, Image: &installed}
	w.request.Publication.DigestsAssetHash = sum(w.pages[digestsKey()].raw)
	w.approve()
	e, err := w.evidence()
	if err != nil {
		t.Fatal(err)
	}
	if e.Observer.Action != protocol.ObserverKeep || *e.Observer.Image != installed {
		t.Errorf("observer = %+v", e.Observer)
	}
}

func TestForRequest_RefusesTheObserver(t *testing.T) {
	t.Parallel()
	tag := string(releaseTag) + "-amd64"
	for _, r := range []refusal{
		{"kept although the release has one", func(w *world) {
			w.request.Observer = protocol.Observer{Action: protocol.ObserverKeep}
			w.approve()
		}, admission.ErrRefused, "differs from the verified release"},
		{"published but missing", func(w *world) { delete(w.images.image("observer").manifests, tag) }, admission.ErrRefused, "observer image is missing"},
		{"another image under the tag", func(w *world) {
			i := w.images.image("observer")
			i.manifests[tag] = i.manifests[i.single("other", amd64)]
		}, admission.ErrRefused, "does not come from a finished publication"},
		{"registry error", func(w *world) {
			w.images.image("observer").fail["manifest "+tag] = errors.New("status 502")
		}, admission.ErrUnavailable, "aboutme-observer"},
		{"unreadable package", func(w *world) {
			w.images.denied[observer.Image{Owner: "dntmakers", Component: "observer"}] = errors.New("denied")
		}, admission.ErrUnavailable, "aboutme-observer"},
		{"no parts list", func(w *world) {
			i := w.images.image("observer")
			i.attested[string(w.images.observerDigest())] = observer.Attestations{Provenance: i.attested[string(w.images.observerDigest())].Provenance}
		}, admission.ErrRefused, "no signed parts list"},
		{"no build record", func(w *world) {
			delete(w.images.image("observer").attested, string(w.images.observerDigest()))
		}, admission.ErrRefused, "no build record"},
	} {
		r.check(t)
	}
}

func TestForRequest_RefusesFailedOrMissingCI(t *testing.T) {
	t.Parallel()
	for _, commit := range []struct {
		name string
		of   func(*world) string
	}{{"coordinator", func(w *world) string { return w.ciKey(w.remote.main) }}, {"source", func(w *world) string { return w.ciKey(w.remote.source) }}} {
		run := func(alter func(object)) func(*world) {
			return func(w *world) { alter(w.first(commit.of(w), "workflow_runs")) }
		}
		field := func(name string, value any) func(*world) { return run(func(o object) { o[name] = value }) }
		for _, r := range []refusal{
			{"missing", func(w *world) {
				w.object(commit.of(w))["workflow_runs"], w.object(commit.of(w))["total_count"] = []any{}, 0
			}, admission.ErrUnavailable, "no CI run"},
			{"pull request only", field("event", "pull_request"), admission.ErrUnavailable, "no CI run"},
			{"another branch only", field("head_branch", "feat/x"), admission.ErrUnavailable, "no CI run"},
			{"another commit only", field("head_sha", strings.Repeat("a", 40)), admission.ErrUnavailable, "no CI run"},
			{"another workflow only", field("workflow_id", 9), admission.ErrUnavailable, "no CI run"},
			{"pending", field("status", "queued"), admission.ErrUnavailable, "not finished"},
			{"failed", field("conclusion", "failure"), admission.ErrRefused, "CI did not succeed"},
			{"stopped", field("conclusion", stopped), admission.ErrRefused, "CI did not succeed"},
			{"unreadable", func(w *world) { w.pages[commit.of(w)].status = http.StatusBadGateway }, admission.ErrUnavailable, "GitHub answered 502"},
			{"second page", func(w *world) {
				w.pages[commit.of(w)].header = func(h http.Header) { h.Set("Link", `<https://api.github.com/x?page=2>; rel="next"`) }
			}, admission.ErrRefused, "another page"},
			{"newer run failed", func(w *world) {
				list := w.object(commit.of(w))
				newer := clone(w.t, w.first(commit.of(w), "workflow_runs"))
				newer["id"], newer["conclusion"] = 99999999999, "failure"
				list["workflow_runs"], list["total_count"] = append(asList(w.t, list["workflow_runs"]), newer), 2
			}, admission.ErrRefused, "CI did not succeed"},
			{"failed in the final round", func(w *world) {
				w.onSecondRound(commit.of(w), func() { w.first(commit.of(w), "workflow_runs")["conclusion"] = "failure" })
			}, admission.ErrRefused, "CI did not succeed"},
		} {
			r.name = commit.name + " " + r.name
			r.check(t)
		}
	}
	w := newWorld(t, shared)
	w.first(w.ciKey(w.remote.main), "workflow_runs")["run_attempt"] = 3
	if _, err := w.evidence(); err != nil {
		t.Errorf("a successful later CI attempt was refused: %v", err)
	}
}
