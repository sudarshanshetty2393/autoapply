package entity

type SkillYear struct {
	BaseModel
	UserId string
	Skill  string
	Years  float64
}
