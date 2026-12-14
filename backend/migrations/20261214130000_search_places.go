package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261214130000_search_places: a search says where a person can work as structured places (anywhere in
// India, Indian cities, remote jobs open to India, countries) instead of free text, and how much experience they
// have as a band that also sets the title levels they see. Free-text locations become places; the skip words that
// stood in for seniority (Senior, Lead, Manager…) go, since the band handles them.
func Migration20261214130000_search_places() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261214130000_search_places",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`ALTER TABLE search_profiles ADD COLUMN IF NOT EXISTS places text[] DEFAULT '{}'`,
				`ALTER TABLE search_profiles ADD COLUMN IF NOT EXISTS experience_band varchar(16)`,
				`ALTER TABLE search_profiles ADD COLUMN IF NOT EXISTS include_internships boolean NOT NULL DEFAULT false`,
				`UPDATE search_profiles SET places = ARRAY(
					SELECT DISTINCT CASE
						WHEN lower(trim(l)) ~ '^(remote|anywhere|wfh|work from home)' THEN 'REMOTE_INDIA'
						WHEN lower(trim(l)) IN ('india', 'anywhere in india', 'pan india') THEN 'INDIA'
						ELSE 'CITY:' || CASE lower(trim(l))
							WHEN 'bangalore' THEN 'bengaluru' WHEN 'gurgaon' THEN 'gurugram' WHEN 'bombay' THEN 'mumbai'
							WHEN 'new delhi' THEN 'delhi' WHEN 'delhi ncr' THEN 'delhi' WHEN 'ncr' THEN 'delhi'
							WHEN 'madras' THEN 'chennai' WHEN 'calcutta' THEN 'kolkata'
							ELSE regexp_replace(lower(trim(l)), '[^a-z]+', '-', 'g') END
					END FROM unnest(locations) l WHERE trim(l) <> '')
				WHERE cardinality(places) = 0`,
				`UPDATE search_profiles SET experience_band = CASE
					WHEN experience_max_years <= 1 THEN 'FRESHER'
					WHEN experience_max_years <= 3 THEN 'JUNIOR'
					WHEN experience_max_years <= 6 THEN 'MID'
					ELSE 'SENIOR' END
				WHERE experience_band IS NULL`,
				`UPDATE search_profiles SET excluded_title_words = ARRAY(
					SELECT w FROM unnest(excluded_title_words) w
					WHERE lower(w) NOT IN ('senior', 'sr', 'sr.', 'lead', 'staff', 'principal', 'manager', 'intern', 'qa'))`,
				`ALTER TABLE search_profiles DROP COLUMN IF EXISTS locations`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx,
				`ALTER TABLE search_profiles ADD COLUMN IF NOT EXISTS locations text[] NOT NULL DEFAULT '{}'`,
				`UPDATE search_profiles SET locations = ARRAY(
					SELECT CASE WHEN p = 'REMOTE_INDIA' THEN 'Remote' WHEN p = 'INDIA' THEN 'India'
						ELSE initcap(replace(split_part(p, ':', 2), '-', ' ')) END
					FROM unnest(places) p)`,
				`ALTER TABLE search_profiles DROP COLUMN IF EXISTS include_internships`,
				`ALTER TABLE search_profiles DROP COLUMN IF EXISTS experience_band`,
				`ALTER TABLE search_profiles DROP COLUMN IF EXISTS places`,
			)
		},
	}
}
