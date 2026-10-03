package genderenum

type Gender string

const (
	MALE              Gender = "MALE"
	FEMALE            Gender = "FEMALE"
	NON_BINARY        Gender = "NON_BINARY"
	OTHER             Gender = "OTHER"
	PREFER_NOT_TO_SAY Gender = "PREFER_NOT_TO_SAY"
)

var GenderEnumMap = map[string]Gender{
	"MALE":              MALE,
	"FEMALE":            FEMALE,
	"NON_BINARY":        NON_BINARY,
	"OTHER":             OTHER,
	"PREFER_NOT_TO_SAY": PREFER_NOT_TO_SAY,
}
