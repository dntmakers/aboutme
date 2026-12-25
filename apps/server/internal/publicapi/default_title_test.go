package publicapi

import (
	"testing"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/publicresume"
)

func TestPageTitleFollowsTheResumeLanguage(t *testing.T) {
	custom := "Hồ sơ của Khoa"
	for _, test := range []struct {
		name, lng, want string
		publicTitle     *string
	}{
		{name: "vietnamese", lng: "vi", want: "Khoa — CV"},
		{name: "english", lng: "en", want: "Khoa — Resume"},
		{name: "owner title", lng: "vi", publicTitle: &custom, want: custom},
	} {
		t.Run(test.name, func(t *testing.T) {
			resume := publicresume.PublicResume{Slug: "khoa", Lng: test.lng, Document: publicresume.PublicResumeDocument{
				PersonalDetails: publicresume.PublicPersonalDetails{FullName: "Khoa"},
			}}
			if got := expectedPublicPage(resume, test.publicTitle, nil).Title; got != test.want {
				t.Errorf("title = %q, want %q", got, test.want)
			}
		})
	}
}

func TestProjectOwnerWithoutANameFollowsTheResumeLanguage(t *testing.T) {
	for lng, want := range map[string]string{"vi": "CV", "en": "Resume"} {
		owner := projectPageResume(projectTestInput(t, projectTestSnapshot(lng, "", nil, schema.MmYyyy, false), 1)).OwnerName
		if owner != want {
			t.Errorf("%s: ownerName = %q, want %q", lng, owner, want)
		}
	}
}
