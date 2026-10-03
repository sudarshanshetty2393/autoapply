package extractionstatusenum

type ExtractionStatus string

const (
	NOT_STARTED ExtractionStatus = "NOT_STARTED"
	PENDING     ExtractionStatus = "PENDING"
	DONE        ExtractionStatus = "DONE"
	FAILED      ExtractionStatus = "FAILED"
)

var ExtractionStatusEnumMap = map[string]ExtractionStatus{
	"NOT_STARTED": NOT_STARTED,
	"PENDING":     PENDING,
	"DONE":        DONE,
	"FAILED":      FAILED,
}
