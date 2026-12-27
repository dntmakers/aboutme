package publicformat

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"danny.vn/aboutme/apps/server/internal/publicresume"
)

const knowledgeManifest = "../../../web/app/knowledge/manifest.json"

func TestKnowledgeArticles_EqualTheManifestsPublishedArticles(t *testing.T) {
	raw, err := os.ReadFile(knowledgeManifest)
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Version  int `json:"version"`
		Articles []struct {
			Slug      string          `json:"slug"`
			Published json.RawMessage `json:"published"`
			Title     struct {
				VI string `json:"vi"`
				EN string `json:"en"`
			} `json:"title"`
		} `json:"articles"`
	}
	if err = json.Unmarshal(raw, &manifest); err != nil || manifest.Version != 1 {
		t.Fatalf("manifest version %d: %v", manifest.Version, err)
	}
	var want []string
	for _, article := range manifest.Articles {
		if string(article.Published) != "false" {
			want = append(want, article.Slug+"|"+article.Title.VI+"|"+article.Title.EN)
		}
	}
	got := make([]string, 0, len(knowledgeArticles))
	for _, article := range knowledgeArticles {
		got = append(got, article.slug+"|"+article.vi+"|"+article.en)
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("knowledgeArticles:\n%s\nmanifest:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestKnowledgeArticles_SitemapAndLLMSHoldBothAddresses(t *testing.T) {
	origin, err := publicresume.ParsePublicOrigin("https://aboutme.example", "production")
	if err != nil {
		t.Fatal(err)
	}
	sitemap, err := Sitemap(origin, nil)
	if err != nil {
		t.Fatal(err)
	}
	llms, err := LLMS(origin, nil)
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{"/guide", "/guide/en"}
	for _, article := range knowledgeArticles {
		paths = append(paths, "/guide/"+article.slug, "/guide/en/"+article.slug)
	}
	for _, path := range paths {
		address := "https://aboutme.example" + path
		if !strings.Contains(string(sitemap), "<loc>"+address+"</loc>") {
			t.Errorf("sitemap lacks %s", path)
		}
		if !strings.Contains(string(llms), "]("+address+")") {
			t.Errorf("llms.txt lacks %s", path)
		}
	}
	_, after, found := strings.Cut(string(llms), "## Site")
	if !found || !strings.Contains(after, "\n## Guides\n") {
		t.Fatal("llms.txt has no Guides section after Site")
	}
}
