package crawlstatusenum

type CrawlStatus string

const (
	NEVER       CrawlStatus = "NEVER"
	OK          CrawlStatus = "OK"
	FAILED      CrawlStatus = "FAILED"
	UNSUPPORTED CrawlStatus = "UNSUPPORTED"
)

var CrawlStatusEnumMap = map[string]CrawlStatus{
	"NEVER":       NEVER,
	"OK":          OK,
	"FAILED":      FAILED,
	"UNSUPPORTED": UNSUPPORTED,
}
