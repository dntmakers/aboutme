package resumeapi

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/proposal"
)

func TestProposalDescriptionNamesPartsWithoutTheObjectKey(t *testing.T) {
	t.Parallel()
	document := publishCompleteDocument(t)
	objectKey := "resumes/" + uuid.NewString() + "/photo-0123456789abcdef0123456789abcdef.jpg"
	document.PersonalDetails.Photo = &schema.Photo{Key: objectKey, Crop: &schema.PhotoCrop{X: 0, Y: 0, Width: 1, Height: 1}}
	stored := proposal.Snapshot{Title: "Mine", Doc: document}
	next := proposal.Snapshot{Title: "Mine", Doc: publishCompleteDocument(t)}
	added := "Analyst"
	next.Doc.Content["work"] = schema.NewWorkSection(nil, nil, []schema.WorkEntry{
		{ID: "01890f47-7e8a-7b2a-8d70-9a1f2c3d4e61", JobTitle: &added},
		next.Doc.Content["work"].WorkEntries[0],
	})
	parts, err := proposal.Diff(stored, next)
	if err != nil {
		t.Fatal(err)
	}
	change := proposal.Change{ID: uuid.New(), Sequence: 1, Parts: parts, SchemaVersion: int32(document.SchemaVersion)}
	evaluation, err := proposal.Evaluate(stored, []proposal.Change{change}, nil, func(d schema.Resume) schema.Resume { return d })
	if err != nil {
		t.Fatal(err)
	}
	got, err := describeProposal(proposal.OwnerProposal{Proposal: proposal.Proposal{ID: uuid.New(), Changes: []proposal.Change{change}}}, evaluation, nil)
	if err != nil {
		t.Fatal(err)
	}
	encoded := string(mustResumeTestJSON(t, got))
	if strings.Contains(encoded, objectKey) || strings.Contains(encoded, `"object"`) {
		t.Fatalf("description holds the photo object: %s", encoded)
	}
	items := map[string]proposalItemJSON{}
	for _, item := range got.Changes[0].Items {
		items[item.Key] = item
	}
	if !slices.IsSortedFunc(got.Changes[0].Items, func(a, b proposalItemJSON) int { return strings.Compare(a.Key, b.Key) }) {
		t.Fatal("items are not in key order")
	}
	photo := items["photo:object"]
	if string(photo.Current) != "true" || string(photo.Proposed) != "false" {
		t.Fatalf("photo item = %s / %s", photo.Current, photo.Proposed)
	}
	order := items["section:work:entryOrder"]
	if order.Target.Section == nil || order.Target.Section.SectionType != schema.Work ||
		!strings.Contains(string(order.Proposed), `"label":"Analyst"`) || !strings.Contains(string(order.Current), `"label":"Mathematician"`) {
		t.Fatalf("order item = %+v %s %s", order.Target, order.Current, order.Proposed)
	}
	entry := items["entry:work:01890f47-7e8a-7b2a-8d70-9a1f2c3d4e61"]
	if entry.Target.Entry == nil || entry.Target.Entry.Label != "Analyst" || entry.Current != nil || entry.Target.Field != nil {
		t.Fatalf("entry item = %+v", entry)
	}
}

func TestProposalDataStaysInPrivatePackages(t *testing.T) {
	t.Parallel()
	allowed := []string{"accountapi", "mcpapi", "oauthsrv", "privacyretention", "projectapi", "proposal", "resumeapi", "resumeclaim", "store"}
	root := ".."
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return walkErr
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		owner, _, _ := strings.Cut(filepath.ToSlash(relative), "/")
		if slices.Contains(allowed, owner) || filepath.ToSlash(relative) == "auth/native_operations.go" {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imported := range file.Imports {
			if name := imported.Path.Value; strings.HasSuffix(name, `/internal/proposal"`) || strings.HasSuffix(name, `/internal/resumeclaim"`) {
				t.Errorf("%s imports %s", path, name)
			}
		}
		readsProjects := strings.Contains(string(source), "ProjectProposal") && filepath.ToSlash(relative) != "project/store.go"
		if strings.Contains(string(source), "ResumeProposal") || readsProjects {
			t.Errorf("%s reads proposals", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestProposalPresentsAnUnreadableStructureAsNull(t *testing.T) {
	t.Parallel()
	index := &proposalIndex{}
	key := proposal.Key{Kind: proposal.KindStructure}
	for name, value := range map[string]string{"absent": ``, "wrong shape": `["work"]`, "wrong column": `{"main":"work","sidebar":[]}`} {
		got, err := index.present(key, []byte(value))
		if err != nil {
			t.Fatal(err)
		}
		if got != nil {
			t.Errorf("%s structure = %s, want null", name, got)
		}
	}
	got, err := index.present(key, []byte(`{"main":["work"],"sidebar":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"main":[{"key":"work","sectionType":"work","displayName":""}],"sidebar":[]}`; string(got) != want {
		t.Fatalf("structure = %s, want %s", got, want)
	}
}
