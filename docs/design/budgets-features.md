# Feature budgets

Limits of single features. [Numeric budgets](budgets.md) owns the rule for
changing a number, the shared runtime bounds and the benchmark protocol.

## Skill evidence

| Budget                      | Limit                                                                    | Where enforced                              |
| --------------------------- | ------------------------------------------------------------------------ | ------------------------------------------- |
| Skill evidence reads        | Count against resume reads per account and IP                            | Resume route limiter, same instance         |
| `get_skill_evidence` calls  | Count against `/mcp` tool calls per token and per user                   | OAuth and MCP rate policies                 |
| Distinct skills in one view | ≤ 100; a later one sets `truncated`                                      | `internal/skillevidence`                    |
| Skill term                  | Shown form and key ≤ 120 characters each; a longer term is dropped       | `internal/skillevidence`                    |
| Skill evidence response     | ≤ 2,097,152 bytes, which the caps above guarantee; never cut             | Worst-case test in `internal/skillevidence` |
| Queries per read            | ≤ 4, in one read-only transaction                                        | `internal/skillevidenceapi`                 |
| Alias file                  | ≤ 500 keys and 2,000 variants, each 1 to 40 characters; checked at start | `internal/skillevidence`                    |
| Career and interview guides | ≤ 16 KiB per guide and language, shared rules included                   | Guide registry test                         |

The [skill evidence design](skill-evidence.md) owns the rules these bound. The
view stores nothing, so it has no retention row.

## Knowledge and tracks

| Budget                                                  | Limit                                                    | Where enforced                        |
| ------------------------------------------------------- | -------------------------------------------------------- | ------------------------------------- |
| Knowledge articles in the manifest                      | 40                                                       | Manifest test                         |
| Knowledge article slug, title, summary                  | 3 to 60 characters; at most 70; 50 to 160                | Manifest test                         |
| Knowledge article sections, actions, sources            | 2 to 8; 1 or 2; at most 8                                | Article module test                   |
| Track entries per account                               | 1,000                                                    | Owner-locked track store              |
| Track entry text per account                            | 4,194,304 bytes of `byte_size`                           | Owner-locked track store              |
| Track entry title and body                              | 120 characters; 8,192 UTF-8 bytes                        | Track validation and database checks  |
| Track entry technologies                                | 10, each at most 40 characters                           | Track validation                      |
| Track entry links                                       | 5; HTTPS address at most 1,024 bytes; label at most 80   | Track validation                      |
| Track entry date                                        | 1970-01-01 to the day after the server's UTC date        | Track validation                      |
| Track list page, search text, technology names returned | 1 to 100, default 50; 1 to 80 characters; 200            | Tracks list route                     |
| Track request body                                      | 65,536 bytes                                             | Tracks transport                      |
| Track reads and writes                                  | Count against resume reads and writes per account and IP | Resume route limiters, same instances |

## Shared review

| Budget                                           | Limit                                                                              | Where enforced                                |
| ------------------------------------------------ | ---------------------------------------------------------------------------------- | --------------------------------------------- |
| Reviews per resume; per resume and writer        | 50; 1                                                                              | Save under the resume lock; unique constraint |
| Reviews an account may have written              | 50 standing; 10 created in 24 hours; both count reviews deleted in the last 7 days | Save under the writer's account lock          |
| Review saves per account                         | 30/hour                                                                            | Review save limiter                           |
| Other review reads and writes                    | Count against resume reads and writes per account and IP                           | Resume route limiters, same instances         |
| Comments per review                              | 20, plus one overall note                                                          | Text rules and database constraint            |
| Comment, overall note, typed name                | 1,000, 2,000 and 80 characters                                                     | Text rules and database constraints           |
| Comment text per review; save body; other bodies | 8 KiB; 32 KiB; 8 KiB of UTF-8                                                      | Text rules; review routes                     |
| Blocks per account                               | 200                                                                                | Block transaction                             |
| Marker of a deleted review                       | 7 days, then the daily sweep; 200 newest listed per resume                         | Privacy sweep; reads filter at 7 days         |
| Review age                                       | under 180 days from the last save; daily sweep at 178 days; 1,000/page; 10,000/run | Privacy sweep; reads filter at 180 days       |
