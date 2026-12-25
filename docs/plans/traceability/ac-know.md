# AC-KNOW traceability rows

Nine acceptance-criterion rows use the `AC-KNOW-` prefix, for the Knowledge pages ([design](../../design/knowledge.md), [articles](../../design/knowledge-articles.md), [page design](../../design/ui/knowledge.md)). The design was decided on 2026-12-25 under the owner's instruction for roadmap v1.x; only the server discovery files have landed here. See [README.md](./README.md) for matrix rules and the full prefix index.

| ID | Design clause | Statement | Phase/task | State | Test/UAT reference |
| - | - | - | - | - | - |
| AC-KNOW-001 | Routes | `/guide`, `/guide/en`, `/guide/{article}` and `/guide/en/{article}` serve the index and each published article; an unknown, reserved or unpublished slug is 404; `/guide/mcp` is unchanged; the public-root registry does not change | v1.x | PLANNED | None yet |
| AC-KNOW-002 | Language | A Knowledge page's chrome, text and `html lang` follow its address under either locale cookie value; a visit writes no cookie and never redirects by language; the toggle goes to the same page in the other language and writes the cookie | v1.x | PLANNED | None yet |
| AC-KNOW-003 | Content format | Every manifest article has both language modules within the type bounds; a module holds data only; every link is an allowed product path or an `https` source | v1.x | PLANNED | None yet |
| AC-KNOW-004 | Content format: writing rules | Each first-set article follows its outline and states no rule the resume guide lacks, no unsourced statistic and no real person or employer; a Vietnamese reader reviewed the Vietnamese text | v1.x | PLANNED | None yet |
| AC-KNOW-005 | Links into the product | Each of the five product entry points links a published article in the interface language; article actions use only the allowed targets; no link carries a tracking parameter | v1.x | PLANNED | None yet |
| AC-KNOW-006 | SEO and discovery: head | Each page sends no `noindex` and carries its own canonical, the same three `hreflang` links on both pages of a pair, and on an article one `Article` data block with no rating, review or count and a visible updated date | v1.x | PLANNED | None yet |
| AC-KNOW-007 | SEO and discovery: files | `sitemap.xml` and `llms.txt` list both index pages and both addresses of every published article, and the Go list equals the manifest | v1.x | LANDED | `publicformat/knowledge_test.go`; missing: a recorded run |
| AC-KNOW-008 | Security and privacy | The pages read no API, set no cookie on a visit, count nothing and render every string as text under the unchanged app content security policy | v1.x | PLANNED | None yet |
| AC-KNOW-009 | Page design | The index and an article hold at 390 and 1440 px in both languages and themes with no horizontal overflow from 320 px and no serious or critical axe violation; an example's verdict is told by mark and label, not color | v1.x | PLANNED | None yet |
