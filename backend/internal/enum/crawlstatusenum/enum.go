package crawlstatusenum

type CrawlStatus string

const (
	NEVER       CrawlStatus = "NEVER"
	OK          CrawlStatus = "OK"
	FAILED      CrawlStatus = "FAILED"
	UNSUPPORTED CrawlStatus = "UNSUPPORTED"
	BLOCKED     CrawlStatus = "BLOCKED" // the site lets people in but not crawlers
)

var CrawlStatusEnumMap = map[string]CrawlStatus{
	"NEVER":       NEVER,
	"OK":          OK,
	"FAILED":      FAILED,
	"UNSUPPORTED": UNSUPPORTED,
	"BLOCKED":     BLOCKED,
}
