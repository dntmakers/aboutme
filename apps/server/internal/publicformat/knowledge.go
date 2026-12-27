package publicformat

var knowledgeArticles = []struct{ slug, vi, en string }{
	{"resume-language", "CV tiếng Việt hay tiếng Anh: chọn thế nào?", "Vietnamese or English: choosing your resume language"},
	{"resume-sections", "CV IT cần những mục nào?", "Which sections a tech resume needs"},
	{"english-terms", "Giữ thuật ngữ tiếng Anh trong CV tiếng Việt", "Keeping English terms in a Vietnamese resume"},
	{"achievement-bullets", "Viết gạch đầu dòng có kết quả, không chỉ có nhiệm vụ", "Write bullets that show results, not duties"},
	{"entry-details", "Ngày tháng, học vấn, ngoại ngữ và chứng chỉ", "Dates, education, languages and certificates"},
	{"ats-basics", "ATS đọc được gì trong CV của bạn?", "What an ATS reads in your resume"},
	{"first-resume", "CV đầu tiên khi chưa có kinh nghiệm", "Your first resume with no work experience"},
	{"projects-as-proof", "Biến dự án thành bằng chứng", "Turn projects into proof"},
	{"keep-a-record", "Ghi lại việc bạn học và làm", "Keep a record of what you learn and do"},
}

const (
	knowledgeIndexPath   = "/guide"
	knowledgeEnglishPath = "/guide/en"
)

type knowledgePage struct{ path, title string }

func knowledgePages() []knowledgePage {
	pages := make([]knowledgePage, 0, 2*len(knowledgeArticles)+2)
	pages = append(pages, knowledgePage{knowledgeIndexPath, "Cẩm nang"}, knowledgePage{knowledgeEnglishPath, "Guides"})
	for _, article := range knowledgeArticles {
		pages = append(pages,
			knowledgePage{knowledgeIndexPath + "/" + article.slug, article.vi},
			knowledgePage{knowledgeEnglishPath + "/" + article.slug, article.en})
	}
	return pages
}
