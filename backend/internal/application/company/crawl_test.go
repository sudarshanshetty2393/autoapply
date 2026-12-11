package company

import (
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/source"
)

func TestCrawledJobsAreStoredWithoutFillerButHashedAsPublished(t *testing.T) {
	published := "About Acme\n" + strings.Repeat("Acme has served sellers across the country for many years with pride.\n", 8) +
		"\nRequirements\n" + strings.Repeat("• Go and PostgreSQL in production every single day.\n", 8) +
		"\nBenefits\n• Medical insurance\n"

	job := toJob(entity.Company{}, source.JobRecord{ExternalId: "1", Title: "Engineer", JdText: published}, time.Now())

	if strings.Contains(job.JdText, "served sellers") || strings.Contains(job.JdText, "Medical insurance") || !strings.Contains(job.JdText, "Go and PostgreSQL") {
		t.Errorf("stored text = %q", job.JdText)
	}
	if !job.JdTrimmed {
		t.Error("a job stripped at crawl time is marked trimmed, so the cleanup leaves it alone")
	}
	// the hash is of the published text: jobs stored before this change don't all look changed (and get re-read)
	if job.JdHash != source.Hash(published) {
		t.Error("the hash must stay on the text as published")
	}
}
