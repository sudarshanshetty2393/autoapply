package resume

const (
	ContentTypePDF = "application/pdf"
	pdfMagic       = "%PDF-"

	LockStateDraft    = "DRAFT"
	LockStateLocked   = "LOCKED"
	LockStateEditable = "EDITABLE"

	VersionDraft = "draft"

	MaxRoleTagLength  = 30
	MaxSkillLength    = 40
	MaxFileNameLength = 100
	BytesPerMB        = 1 << 20

	MsgResumeNotFound    = "resume not found"
	MsgAtsNotReady       = "this resume hasn't been checked yet; try again in a minute"
	MsgVersionNotFound   = "resume version not found"
	MsgOnlyPDF           = "only PDF files are allowed"
	MsgIdenticalFile     = "this file is identical to the current version"
	MsgNothingToConfirm  = "there is no new file to confirm"
	MsgConfirmFirst      = "confirm the resume first"
	MsgChooseOtherDef    = "make another resume the default first"
	MsgNoDraft           = "this resume has no draft version"
	MsgFileRequired      = "file is required"
	MsgNoTextFound       = "no text found in the PDF; is it a scanned image? upload a text PDF"
	MsgExtractionFailure = "text extraction failed: "
)
