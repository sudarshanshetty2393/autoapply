package skillyear

type SkillYearItem struct {
	Skill string  `json:"skill" validate:"required,min=1,max=40"`
	Years float64 `json:"years" validate:"gte=0,lte=40"`
}

type SaveSkillYearsRequest struct {
	Items []SkillYearItem `json:"items,omitempty" validate:"dive"`
}
