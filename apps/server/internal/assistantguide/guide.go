package assistantguide

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"slices"
)

const (
	Vietnamese      = "vi"
	English         = "en"
	DefaultLanguage = Vietnamese
)

const (
	ReviewResume   = "review_resume"
	CompareJobPost = "compare_job_post"
)

var ErrUnknown = errors.New("assistant guide: unknown name or language")

//go:embed text/*.md
var texts embed.FS

type Guide struct {
	Name        string
	Title       string
	Description string
	blocks      []string
}

func All() []Guide {
	return []Guide{
		{
			Name:        ReviewResume,
			Title:       "Đánh giá CV / Review a resume",
			Description: "Đánh giá một CV theo cấu trúc, bằng chứng, độ dài và ngôn ngữ. / Review one resume for structure, evidence, length and language.",
			blocks:      []string{"rules", "review_resume", "rubric"},
		},
		{
			Name:        CompareJobPost,
			Title:       "So sánh CV với tin tuyển dụng / Compare with a job post",
			Description: "So sánh một CV với tin tuyển dụng bạn dán vào cuộc trò chuyện. / Compare one resume with a job post you paste in the chat.",
			blocks:      []string{"rules", "compare_job_post"},
		},
	}
}

func Names() []string {
	guides := All()
	names := make([]string, len(guides))
	for i, guide := range guides {
		names[i] = guide.Name
	}
	return names
}

func Languages() []string { return []string{Vietnamese, English} }

func Lookup(name string) (Guide, bool) {
	for _, guide := range All() {
		if guide.Name == name {
			return guide, true
		}
	}
	return Guide{}, false
}

func Text(name, language string) (string, error) {
	guide, ok := Lookup(name)
	if !ok || !slices.Contains(Languages(), language) {
		return "", ErrUnknown
	}
	blocks := make([][]byte, len(guide.blocks))
	for i, block := range guide.blocks {
		content, err := texts.ReadFile("text/" + block + "." + language + ".md")
		if err != nil {
			return "", fmt.Errorf("assistant guide %s: %w", block, err)
		}
		blocks[i] = content
	}
	return string(bytes.Join(blocks, []byte("\n"))), nil
}
