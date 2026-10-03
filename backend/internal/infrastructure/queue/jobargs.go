package queue

// Job arguments. Each Kind() is the job's name in the river_job table.

const (
	KindExtractResumeText = "extract_resume_text"
)

// ExtractResumeTextArgs asks the worker to read the text out of one confirmed resume version.
type ExtractResumeTextArgs struct {
	VersionId string `json:"versionId"`
}

func (ExtractResumeTextArgs) Kind() string { return KindExtractResumeText }
