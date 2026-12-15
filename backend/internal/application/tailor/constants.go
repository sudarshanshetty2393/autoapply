package tailor

const (
	MsgMatchNotFound    = "match not found"
	MsgNoTailored       = "this match has no tailored resume"
	MsgOnlyInReview     = "tailoring is only for jobs waiting for your approval"
	MsgResumeNotRead    = "the resume for this job hasn't been read yet; try again in a few minutes"
	MsgAIBusy           = "the AI is busy right now; try again in a minute"
	MsgTailorsUsed      = "you've used today's %d tailorings; try again tomorrow"
	MsgTailoredOutdated = "this job now uses another resume; tailor it again"
	MsgApprovedTailored = "Approved with a resume tailored for this job"
	MsgPrintFailed      = "The tailored resume couldn't be built; approve again, with or without it"
	MsgPreviewFailed    = "the preview couldn't be drawn"
	MsgStaleTailored    = "this tailored resume was changed or made again elsewhere; reload to see the latest"
	MsgAlreadyTailoring = "this job is being tailored already; it will be ready in a moment"
	MsgEmptyResume      = "the resume is empty; keep at least one job, project, school or skill"
)
