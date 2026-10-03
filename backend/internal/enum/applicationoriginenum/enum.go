package applicationoriginenum

// ApplicationOrigin says who finished the application: the bot (AUTO), a dry run the user asked for (TEST),
// the user by hand (MANUAL) or the browser extension (EXTENSION).
type ApplicationOrigin string

const (
	AUTO      ApplicationOrigin = "AUTO"
	TEST      ApplicationOrigin = "TEST"
	MANUAL    ApplicationOrigin = "MANUAL"
	EXTENSION ApplicationOrigin = "EXTENSION"
)

var ApplicationOriginEnumMap = map[string]ApplicationOrigin{
	"AUTO":      AUTO,
	"TEST":      TEST,
	"MANUAL":    MANUAL,
	"EXTENSION": EXTENSION,
}
