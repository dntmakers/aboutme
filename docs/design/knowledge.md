# Knowledge

Knowledge is a set of public guidance pages for junior developers and new
graduates in Vietnam. The first set turns the
[Vietnam tech resume guide](vietnam-tech-resumes.md) into articles a job seeker
can read, in Vietnamese and English. The pages are static: their text is
versioned in the repository, and there is no editor, no database table, no API
and no account data on them. The [page design](ui/knowledge.md) owns layout and
interface copy.

Status: decided on 2026-12-25 under the owner's instruction that roadmap v1.x
designs choose and record their own decisions. Built; the browser proofs have no
recorded run.

## Decisions

| ID  | Decision                                                                                                | Reason                                                                                         |
| --- | ------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| K1  | Pages live under the existing `guide` root: `/guide` and `/guide/{article}`                             | The root is reserved for "any later page under `/guide/`"; no registry, Caddy or slug change   |
| K2  | Each language has its own address: Vietnamese at `/guide/{article}`, English at `/guide/en/{article}`   | Search engines need one address per language; a cookie hides the English text from them        |
| K3  | A Knowledge page is in one language, chrome included, set by its address and never by the locale cookie | The page language must be obvious and stable for a shared link, as on a public resume page     |
| K4  | Text is typed TypeScript data, one module per article and language, rendered as text                    | The MCP guide and legal pages already work this way; no parser, no raw HTML, no new dependency |
| K5  | Every article ships in both languages                                                                   | One rule for links, `hreflang` pairs and tests; no fallback page                               |
| K6  | Articles are indexable and listed in `sitemap.xml` and `llms.txt`                                       | They hold no personal data and exist to be found                                               |
| K7  | The header link "Kết nối AI" becomes "Cẩm nang" / "Guides" to the index; the MCP guide is a card on it  | The header already holds three public links and must not overflow at 704, 768 or 1024 px       |
| K8  | No comments, reactions, view counts, search box, newsletter or author pages                             | Each needs stored data or moderation; ADR 0003 allows no operator surface                      |
| K9  | The resume guide stays the rule authority; an article never states a rule the guide does not hold       | One home per fact; samples, the review rubric and articles then agree                          |
| K10 | A fact about a test scale, a law or a third party appears only with its first-party source              | The guide marks one secondary source as unverified; an article must not repeat it as fact      |

K2 and K3 do not change [ADR 0021](../adr/0021-bilingual-resume-workspace.md).
That record governs localized routes, whose interface language is the cookie.
Knowledge routes are content routes: the article has a language as a resume has,
and the chrome around it follows that language, as public resume chrome follows
the resume language ([localization](localization.md)).

## Routes

| Path                  | Page                      | Language          |
| --------------------- | ------------------------- | ----------------- |
| `/guide`              | Index                     | Vietnamese        |
| `/guide/en`           | Index                     | English           |
| `/guide/{article}`    | Article                   | Vietnamese        |
| `/guide/en/{article}` | Article                   | English           |
| `/guide/mcp`          | [MCP guide](mcp-guide.md) | The locale cookie |

- **Reserved root.** `guide` is already a `nuxt` root in
  `packages/publicroots/public-roots.v11.json`, so it cannot be claimed as a
  resume slug and Caddy already sends it to Nuxt. The registry version, the
  generated matcher, the Go slug-claim set and the parity fixtures do not
  change, and no migration runs.
- **Article slug.** `^[a-z0-9]+(-[a-z0-9]+)*$`, 3 to 60 characters, unique in
  the manifest, and never `mcp` or `en`. The slug is the same in both languages
  and is English, as every fixed root is.
- **Unknown addresses.** A slug outside the manifest, `/guide/en/mcp`, an
  uppercase letter, a trailing segment or an article whose `published` is false
  gets the existing error page with HTTP 404. Nuxt decides from the manifest
  alone.
- **Static routes win.** Nuxt matches `guide/mcp.vue` and `guide/en/index.vue`
  before `guide/[article].vue`; a test requests `/guide/mcp` and `/guide/en` and
  checks each page's test id.
- The pages are server-rendered, read no API, set no cookie and show the same
  content signed in or out.

## Language

- The address sets the page language. `/guide/en` and `/guide/en/{article}` are
  English; `/guide` and `/guide/{article}` are Vietnamese. The shell, the
  footer, `html lang`, the title and every string on the page use that language,
  whatever the `aboutme-locale` cookie holds. A visit never writes the cookie.
- The language toggle on a Knowledge page is a pair of links to the same page in
  each language. Choosing one writes the cookie, as the toggle does elsewhere,
  and navigates to that address. The page never redirects by cookie, by
  `Accept-Language` or by location.
- Following a link from a Knowledge page to a page outside Knowledge carries the
  article's language along: it becomes the interface language and is written to
  the cookie, so an English reader stays in English on `/guide/mcp`,
  `/templates` or the sign-in page. It covers every link and menu item on the
  page, header and footer included. A new browser tab reads the stored cookie
  instead.
- Links from the product use the interface language: the header and footer link
  to `/guide/en` when the interface is English, else to `/guide`.
- `useRouteLocale()` returns the Knowledge language for a Knowledge path, the
  cookie language for a localized path and English otherwise. `/guide/mcp` stays
  a localized path.

## Content format

**Manifest.** `apps/web/app/knowledge/manifest.json` is the one list of
articles. Version 1:

```json
{
  "version": 1,
  "groups": ["write", "start", "grow"],
  "articles": [
    {
      "slug": "achievement-bullets",
      "group": "write",
      "published": "2027-01-15",
      "updated": "2027-01-15",
      "title": { "vi": "…", "en": "…" },
      "summary": { "vi": "…", "en": "…" }
    }
  ]
}
```

Array order is the order on the index inside a group. `published` is the date
the article first shipped, or `false` to keep it out of every page, link,
sitemap and test of public output. `updated` changes only when the meaning of
the text changes. `title` is at most 70 characters and `summary` 50 to 160; the
summary is the card text and the meta description.

**Article module.** `apps/web/app/knowledge/articles/{slug}.{vi|en}.ts` default
exports one `KnowledgeArticle` (`apps/web/app/knowledge/types.ts`):

| Field      | Shape                                                                        |
| ---------- | ---------------------------------------------------------------------------- |
| `lead`     | One paragraph of inline runs                                                 |
| `sections` | 2 to 8 of `{ id, heading, blocks }`; `id` is a slug unique in the page       |
| `actions`  | 1 or 2 of `{ label, to }`, where `to` is a product path from the table below |
| `sources`  | 0 to 8 of `{ label, href }`, `https` only                                    |

| Block       | Fields                                                      | Renders as                            |
| ----------- | ----------------------------------------------------------- | ------------------------------------- |
| `paragraph` | `runs`                                                      | `p`                                   |
| `list`      | `ordered`, `items` (each a list of runs)                    | `ul` or `ol`                          |
| `example`   | `verdict` (`good` or `avoid`), `text`, optional `note` runs | A marked example box; `text` is plain |
| `table`     | `caption`, `head` (2 to 4 cells), `rows` (1 to 12)          | `table` with a caption, plain cells   |
| `note`      | `runs`                                                      | An aside                              |

`kind` names the block in code, as in `GuideInline`. `types.ts` exports the run
builders `t` (text), `b` (strong), `c` (code) and `a` (link; an `https` address
is external). The eight first-release articles carry 2026-12-25 as `published`
and `updated`; the release sets the real date if it differs.

Inline runs reuse `GuideInline` from `apps/web/app/i18n/guide.ts` (text, strong,
code and link) and `GuideRichText.vue`. There is no HTML block, image, embed or
script. A module holds data only: it imports its types and the run builders from
`types.ts` and nothing else. `registry.ts` maps each slug and language to a
dynamic import, so a page loads one article and the index loads none.

**Writing rules.**

- An article follows the [guide](vietnam-tech-resumes.md) and the
  [entry rules](vietnam-tech-resumes-entries.md). Where the guide marks a claim
  **(judgment)**, the article words it as advice ("nên", "thường", "usually"),
  never as a fact about employers.
- Vietnamese text keeps English job titles and technology names, as the guide
  rules. The English text is written in English, not translated word by word.
  Both say the same thing, section by section.
- People, employers, schools, emails, phones and links in examples are fictional
  and follow the guide's [sample checklist](vietnam-tech-resumes.md#checklist).
- A product sentence names only shipped behavior. An article that describes a
  feature ships with that feature or later.
- No statistic, salary, hiring rate or employer name appears without a
  first-party source in `sources`. The graduation classification bands stay out
  until the circular the guide cites is checked against its official text.
- A Vietnamese reader reviews the Vietnamese text before release
  ([ADR 0021](../adr/0021-bilingual-resume-workspace.md)).

## Page list

The first set has nine articles in three groups. The
[article list](knowledge-articles.md#page-list) names them, and the
[article outlines](knowledge-articles.md#article-outlines) fix the sections of
each.

## Article outlines

See [Article outlines](knowledge-articles.md#article-outlines).

## Links into the product

An article links into the product in two ways: inline links in its text, and the
action block at its end. Both use only these targets, checked by a test:

| Target                                                    | Signed out                        |
| --------------------------------------------------------- | --------------------------------- |
| `/app/resumes`, `/app/projects`, `/app/tracks`            | The route guard sends to `/login` |
| `/templates`, `/templates?role={role}`, `/templates/{id}` | Public                            |
| `/showcase`, `/guide/mcp`, `/verify`                      | Public                            |
| Another article                                           | Public, in the page's language    |

Links carry no tracking parameter, and no click is counted.

The product links to articles from five places, each a plain link in the
interface language:

| Place                                                 | Article             |
| ----------------------------------------------------- | ------------------- |
| Create resume dialog, under the language choice       | `resume-language`   |
| Template page, under the "What an ATS reads" tab text | `ats-basics`        |
| Language twin checklist                               | `english-terms`     |
| Projects list header, also while the list is empty    | `projects-as-proof` |
| Tracks empty state                                    | `keep-a-record`     |

`KnowledgeLink.vue` renders the first four, with the
[copy](ui/knowledge.md#links-from-the-product); the Tracks page owns the fifth.
`knowledgePath(slug, locale)` in `apps/web/app/knowledge/paths.ts` builds every
such link, and a test fails when a place names a slug the manifest lacks.

## SEO and discovery

- **Indexing.** Knowledge pages send no `noindex`. `isIndexablePath` accepts
  `/guide`, `/guide/en` and the address of each published article in both
  languages, built from the manifest.
- **Head.** Title `<article title> · aboutme.vn`; the index uses "Cẩm nang ·
  aboutme.vn" or "Guides · aboutme.vn". Description is the summary. `canonical`
  is the page's own absolute address. Open Graph and Twitter tags follow
  `useSiteSeo`, with `og:type` `article` on an article, `og:locale` of the page
  language and the site preview image of that language.
- **Language pairs.** Every Knowledge page carries three absolute links:
  `rel="alternate"` with `hreflang="vi"`, `hreflang="en"` and
  `hreflang="x-default"`, the last pointing at the Vietnamese address. The set
  is identical on both pages of a pair
  ([localized versions](https://developers.google.com/search/docs/specialty/international/localized-versions)).
- **Structured data.** An article renders one `Article` JSON-LD data block:
  `headline`, `description`, `inLanguage`, `datePublished`, `dateModified`,
  `mainEntityOfPage`, `image`, and `author` and `publisher` as the
  `Organization` aboutme.vn
  ([Article](https://developers.google.com/search/docs/appearance/structured-data/article)).
  It holds no rating, review or count. The index has none.
- **Visible date.** An article shows "Cập nhật {date}" or "Updated {date}" under
  its title, from `updated`.
- **Sitemap.** `sitemap.xml` lists `/guide`, `/guide/en`, then each published
  article's two addresses in manifest order, after the site pages and before the
  template pages. The format stays `loc` only.
- **`llms.txt`.** A `## Guides` section follows `## Site`: the two index pages,
  then each article's two addresses, each titled in its own language.
- **`robots.txt`** is unchanged.

Go holds the article list in `internal/publicformat/knowledge.go` as slug and
two titles. A test reads the manifest and fails when the two differ, as the
template list test does.

## Navigation

The [page design](ui/knowledge.md#navigation) owns the header, footer and
landing links.

## Security and privacy

- The pages add no route that reads a request body, a cookie, a session or the
  database, so they add nothing for an attacker of accounts, resumes, media or
  sessions to reach.
- Every string renders through Vue text interpolation. A link `href` is a
  product path from the table above or an `https` address in the article's own
  module; a test rejects any other scheme. The pages use the app content
  security policy unchanged, and the JSON-LD block is data the browser never
  runs ([security](security.md#content-security-policy-and-framework-headers)).
- Content changes only through a reviewed commit. A hostile contributor's text
  is caught by review, as any source change is.
- Nothing about a reader is stored: no view count, no script that reports
  reading, no cookie until the reader follows a link out or picks a language.

## Files

| Path                                                                                              | Change                                             |
| ------------------------------------------------------------------------------------------------- | -------------------------------------------------- |
| `apps/web/app/knowledge/manifest.json`                                                            | New: the article list                              |
| `apps/web/app/knowledge/types.ts`, `registry.ts`, `paths.ts`                                      | New: shapes, lazy imports, address helpers         |
| `apps/web/app/knowledge/articles/{slug}.{vi,en}.ts`                                               | New: eighteen modules                              |
| `apps/web/app/i18n/knowledge.ts`                                                                  | New: page chrome copy in both languages            |
| `apps/web/app/composables/useKnowledgeSeo.ts`                                                     | New: head, language pairs and JSON-LD              |
| `apps/web/app/components/knowledge/`                                                              | New: the components the page design names          |
| `apps/web/app/middleware/knowledge-locale.global.ts`                                              | New: carries the article language to the next page |
| `apps/web/app/pages/guide/index.vue`, `guide/[article].vue`                                       | New: Vietnamese routes                             |
| `apps/web/app/pages/guide/en/index.vue`, `guide/en/[article].vue`                                 | New: English routes                                |
| `apps/web/app/i18n/locale.ts`, `composables/useLocale.ts`                                         | Knowledge language from the address                |
| `apps/web/app/i18n/meta.ts`, `components/app/footerRoutes.ts`                                     | Indexable and footer route sets                    |
| `apps/web/app/components/app/AppShell.vue`, `SiteFooter.vue`, `LocaleToggle.vue`, `i18n/shell.ts` | Navigation                                         |
| `apps/server/internal/publicformat/knowledge.go`, `discovery.go`                                  | Article list; sitemap and `llms.txt` entries       |

## Release order

1. One release ships the routes, the index, the eight first articles, the
   navigation change, the sitemap and `llms.txt` entries, and the five product
   links whose targets exist. No migration, flag or floor change. A rollback
   removes the pages and leaves no data.
2. `keep-a-record` and the Tracks empty-state link ship with
   [Tracks](tracks.md). While no consent page offers a tracks scope, the article
   says an assistant cannot read or write tracks; that text changes with the
   release that offers the scopes, and `articles.test.ts` compares it with the
   scopes in the API contract.
3. A later article is one manifest row, two modules and one row in the Go list.

## Tests

| Test                                                    | Proves                                                                                                                                                              |
| ------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `apps/web/test/knowledge/manifest.test.ts`              | Slug grammar and reserved names; unique slugs; both languages for every article; title and summary bounds; dates                                                    |
| `apps/web/test/knowledge/articles.test.ts`              | Every module matches its type bounds; unique section ids; link targets in the allowed table; `https` sources; data only                                             |
| `apps/web/test/knowledge/paths.test.ts`                 | Address helpers, the Knowledge language of each path, and that `/guide/mcp` stays a localized path                                                                  |
| `apps/web/test/knowledge/seo.test.ts`                   | Canonical, the three `hreflang` links on both pages of a pair, no `noindex`, JSON-LD fields                                                                         |
| `apps/web/test/knowledge/pages.nuxt.test.ts`            | Both languages render with `html lang` from the address under either cookie value; unknown, unpublished and reserved slugs are 404                                  |
| `apps/web/test/knowledge/product-links.test.ts`         | Each product entry point links a published article in the interface language                                                                                        |
| `apps/web/test/app/knowledge-locale-middleware.test.ts` | A link out of a guide keeps its language; reading a guide writes no cookie                                                                                          |
| `apps/web/e2e/knowledge.spec.ts`                        | Index and one article at 390 and 1440 px in both languages and themes; the toggle navigates and writes the cookie; no serious axe violation; no horizontal overflow |
| `apps/server/internal/publicformat/knowledge_test.go`   | The Go list equals the manifest's published articles; sitemap and `llms.txt` hold both addresses of each                                                            |
| `apps/web/test/knowledge/localization.test.ts`          | `i18n/knowledge.ts` has identical keys in both languages, as the MCP guide's localization test checks its catalog                                                   |

## Documents that change with implementation

[Product](product.md) (the `guide` sentence and the sitemap list), [web](web.md)
(surfaces, the indexable list and the `hreflang` sentence),
[localization](localization.md) (content routes), [MCP guide](mcp-guide.md) (the
`/guide` page and the header link), [shell](ui/shell-and-editor.md),
[architecture](../architecture.md), and the
[AC-KNOW rows](../plans/traceability/ac-know.md).

## Alternatives rejected

| Option                                         | Why not                                                                                  |
| ---------------------------------------------- | ---------------------------------------------------------------------------------------- |
| A new root such as `/learn` or `/kien-thuc`    | A registry version, a migration check for a claimed slug, and a second place for guides  |
| Language by cookie only, as on `/guide/mcp`    | Crawlers read only Vietnamese, and a shared link shows a different text per reader       |
| `?lang=en`                                     | One more address form to canonicalize, and a query is easy to drop when a link is copied |
| Markdown files with a content module           | A new dependency and an HTML pipeline to sanitize; typed data cannot hold markup         |
| Rendering the design guide directly            | It is an internal rule page in English that names schema fields                          |
| Articles in the database with an editor        | An editor is an operator surface (ADR 0003) and makes text unreviewed                    |
| A Vietnamese address segment (`/guide/vi/...`) | Vietnamese is the default; two addresses for one page                                    |
| Comments, likes or view counts                 | Stored data about readers (ADR 0022) and content to moderate                             |

## Sources

- Google Search Central, managing multilingual sites (different addresses per
  language, one language per page, no automatic redirect):
  <https://developers.google.com/search/docs/specialty/international/managing-multi-regional-sites>
- Google Search Central, localized versions (`hreflang` rules and `x-default`):
  <https://developers.google.com/search/docs/specialty/international/localized-versions>
- Google Search Central, Article structured data:
  <https://developers.google.com/search/docs/appearance/structured-data/article>
- HTML Standard, data blocks:
  <https://html.spec.whatwg.org/multipage/scripting.html#data-block>
