package versionstatusenum

type VersionStatus string

const (
	DRAFT      VersionStatus = "DRAFT"
	CONFIRMED  VersionStatus = "CONFIRMED"
	SUPERSEDED VersionStatus = "SUPERSEDED"
)

var VersionStatusEnumMap = map[string]VersionStatus{
	"DRAFT":      DRAFT,
	"CONFIRMED":  CONFIRMED,
	"SUPERSEDED": SUPERSEDED,
}
