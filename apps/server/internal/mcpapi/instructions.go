package mcpapi

const editingInstructions = "For a resume review, a job post comparison, a career plan or interview practice, call get_guide first and follow it. " +
	"Use list_resumes or get_resume before changing an existing resume. " +
	"Pass the latest decimal revision to each existing-resume mutation and re-read after revision_conflict. " +
	"Every mutation requires a caller-generated idempotency_key UUID; reuse it only for an exact retry and choose a new key for changed intent. " +
	"Mutation results return the complete canonical stored resume. " +
	"Library projects use list_projects, get_project, create_project, update_project and delete_project; " +
	"link_project and refresh_project_entry connect a library project to a resume entry. " +
	"Private track entries use list_track_entries, get_track_entry, create_track_entry, update_track_entry and delete_track_entry. "

const reviewInstructions = "When review.effective is true, start edits from view if it is present, else from state. " +
	"Writes then return outcome proposed and wait for the owner, who accepts or rejects them in the editor; " +
	"the stored resume and its revision do not change, so keep passing that revision. " +
	"list_proposals shows pending changes and their outcomes. " +
	"owner_review_required means only the owner can do this, in the editor: tell them. " +
	"proposal_limit means the owner must decide pending changes first. "

const publishingInstructions = "Publishing and public resume reads are not available."

func serverInstructions(changeReview bool) string {
	if changeReview {
		return editingInstructions + reviewInstructions + publishingInstructions
	}
	return editingInstructions + publishingInstructions
}
