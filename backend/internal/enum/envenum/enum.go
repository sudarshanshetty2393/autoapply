package envenum

type Env string

const (
	LOCAL Env = "local"
	DEV   Env = "dev"
	PROD  Env = "prod"
)

var EnvEnumMap = map[string]Env{
	"local": LOCAL,
	"dev":   DEV,
	"prod":  PROD,
}
