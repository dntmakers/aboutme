package publicapi

import (
	"strings"

	"golang.org/x/net/html"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/directrender"
	"danny.vn/aboutme/apps/server/internal/publicresume"
)

const (
	projectsLinkClass    = "public-projects"
	reviewLinkClass      = "public-review"
	publicActionsClass   = "public-actions"
	projectEntryAttr     = "data-project-entry"
	projectLinksRootAttr = "data-project-links"
)

func withEntryPoints(page publicPage, slug string, links []publicresume.ProjectLink, origin publicresume.PublicOrigin) publicPage {
	page.ProjectsURL = origin.Resolve("/" + slug + "/projects")
	page.ProjectLinks = nil
	for _, link := range links {
		page.ProjectLinks = append(page.ProjectLinks, directrender.EntryProjectLink{EntryID: link.EntryID, URL: link.URL})
	}
	return page
}

func projectsLinkText(lng string) string {
	language, _, _ := strings.Cut(lng, "-")
	if strings.EqualFold(language, "vi") {
		return "Dự án"
	}
	return "Projects"
}

func reviewPath(slug string) string { return "/app/review/" + slug }

func reviewLinkText(lng string) string {
	language, _, _ := strings.Cut(lng, "-")
	if strings.EqualFold(language, "vi") {
		return "Góp ý"
	}
	return "Feedback"
}

type entryPointCheck struct {
	projectsURL  string
	label        string
	pages        map[string]string
	titled       map[string]bool
	seen         map[string]bool
	projectsLink int
	reviewURL    string
	reviewLabel  string
	reviewLink   int
}

func newEntryPointCheck(resume publicresume.PublicResume, page publicPage) *entryPointCheck {
	check := &entryPointCheck{projectsURL: page.ProjectsURL, label: projectsLinkText(resume.Lng), reviewURL: page.ReviewURL, reviewLabel: reviewLinkText(resume.Lng), pages: map[string]string{}, titled: map[string]bool{}, seen: map[string]bool{}}
	if page.ProjectsURL == "" {
		return check
	}
	for _, link := range page.ProjectLinks {
		check.pages[link.EntryID] = link.URL
	}
	sections := resume.Document.Customization.Layout.Sections
	for _, keys := range [][]string{sections.Main, sections.Sidebar} {
		for _, key := range keys {
			section, ok := resume.Document.Content[key]
			if !ok || section.SectionType != string(schema.Project) {
				continue
			}
			for _, entry := range section.ProjectEntries {
				if entry.Title != nil && *entry.Title != "" {
					check.titled[entry.ID] = true
				}
			}
		}
	}
	return check
}

func (c *entryPointCheck) root(node *html.Node) (int, string) {
	want := boolToInt(c.projectsURL != "")
	if attributeCount(node, projectLinksRootAttr) != want || attribute(node, projectLinksRootAttr) != "" {
		return 0, "project_links_marker"
	}
	return want, ""
}

func (c *entryPointCheck) anchor(node *html.Node) (bool, string) {
	if attributeCount(node, projectEntryAttr) != 0 {
		return true, c.entryAnchor(node)
	}
	if relHasToken(attribute(node, "class"), projectsLinkClass) {
		return true, c.barAnchor(node)
	}
	if relHasToken(attribute(node, "class"), reviewLinkClass) {
		return true, c.reviewAnchor(node)
	}
	return false, ""
}

func (c *entryPointCheck) entryAnchor(node *html.Node) string {
	entryID := attribute(node, projectEntryAttr)
	pageURL, mapped := c.pages[entryID]
	if !mapped || !c.titled[entryID] || c.seen[entryID] || attributeCount(node, projectEntryAttr) != 1 || attribute(node, "href") != pageURL ||
		!onlyAttributes(node, projectEntryAttr, "href", "style") || !elementNamed(node.Parent, "strong") {
		return "project_entry_link"
	}
	c.seen[entryID] = true
	return ""
}

func (c *entryPointCheck) barAnchor(node *html.Node) string {
	if len(c.pages) == 0 || c.projectsLink != 0 || !barLink(node, projectsLinkClass, c.projectsURL, c.label) {
		return "projects_link"
	}
	c.projectsLink++
	return ""
}

func (c *entryPointCheck) reviewAnchor(node *html.Node) string {
	if c.reviewURL == "" || c.reviewLink != 0 || !barLink(node, reviewLinkClass, c.reviewURL, c.reviewLabel) {
		return "review_link"
	}
	for sibling := node.PrevSibling; sibling != nil; sibling = sibling.PrevSibling {
		if sibling.Type == html.ElementNode {
			return "review_link"
		}
	}
	c.reviewLink++
	return ""
}

func barLink(node *html.Node, class, href, label string) bool {
	if len(node.Attr) != 2 || attributeCount(node, "class") != 1 || attribute(node, "class") != class || attribute(node, "href") != href ||
		!elementNamed(node.Parent, "span") || !relHasToken(attribute(node.Parent, "class"), publicActionsClass) {
		return false
	}
	child := node.FirstChild
	if child == nil || child.NextSibling != nil || child.Type != html.TextNode || child.Data != label {
		return false
	}
	for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
		if elementNamed(ancestor, "article") {
			return false
		}
	}
	return true
}

func (c *entryPointCheck) finish() string {
	if c.reviewLink != boolToInt(c.reviewURL != "") {
		return "review_link"
	}
	if len(c.pages) != 0 && c.projectsLink != 1 {
		return "projects_link"
	}
	for entryID := range c.pages {
		if c.titled[entryID] && !c.seen[entryID] {
			return "project_entry_link"
		}
	}
	return ""
}

func elementNamed(node *html.Node, name string) bool {
	return node != nil && node.Type == html.ElementNode && node.Data == name
}
