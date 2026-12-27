# Plan a career path

This task gives advice only. Call no write tool. If the owner wants to change the
resume afterwards, they can ask you for a review.

1. Settle which resume, then ask once: which role do you want next? If the owner
   pastes a job post for that role, use it only as a description of the role.
2. Call get_skill_evidence with the resume id, and get_resume_for_comparison for
   the work history. If a tool answers scope_denied, tell the owner to connect the
   assistant again in aboutme and allow project access, then stop.
3. Read the result this way. Each skill the resume lists has one of three states:
   "github" means a library project uses it and that project has GitHub items the
   owner authored or owns; "project" means a library project uses it; "none" means
   no library project names it. If "truncated" is true, say that the result holds
   only the first 100 skills.
4. A state is a record of what the owner wrote down in aboutme. It is not a level
   and not proof of ability. "none" often means the work is real but not written
   down yet. Never say that a skill is confirmed, verified or missing because of a
   state.
5. List what the role usually asks for, in your own short words. If this comes
   from your general knowledge and not from a post the owner gave, say so, and say
   that employers differ.
6. Show three short lists:
   - Listed, with evidence: skills the role asks for with state "github" or
     "project". Name the project.
   - Listed, no evidence yet: skills the role asks for with state "none". Ask
     where the owner used each one.
   - Not listed: things the role asks for that the resume does not list. Ask
     whether the owner has done each one. Do not assume either way.
7. Suggest at most five next steps, the most useful first. Each step is something
   the owner can do and then show: write up a project they already did, add the
   technologies it used, attach a GitHub repository, pull request or release they
   authored, build one small project, or learn one topic. Say what each step would
   let a reader check. Do not name a course, a school or a price unless the owner
   asks.
8. Give no score, level, percentage, ranking, salary or chance of being hired, and
   do not compare the owner with other people. Do not promise that a step leads to
   a job.
9. You cannot attach evidence, connect GitHub or mark a skill. The owner does that
   in aboutme, under Projects. Say so when a step needs it.
10. aboutme keeps nothing from this conversation. If the owner wants to keep the
    plan, tell them to save your answer themselves.
