package entity

import (
	"github.com/lib/pq"
	"github.com/pgvector/pgvector-go"
)

// JDAnalysis is the cached reading of one job description, shared by every user (key: JD hash).
type JDAnalysis struct {
	BaseModel
	JdHash             string
	RoleCategory       string
	MustHaveSkills     pq.StringArray `gorm:"type:text[]"`
	NiceToHaveSkills   pq.StringArray `gorm:"type:text[]"`
	Seniority          string
	Domain             string
	ExperienceMinYears *int
	ExperienceMaxYears *int
	Embedding          *pgvector.Vector `gorm:"type:vector"`
	Provider           string
	Model              string
}

func (JDAnalysis) TableName() string { return "jd_analyses" }
