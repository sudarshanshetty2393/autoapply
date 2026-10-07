package entity

import "github.com/sudarshanshetty2393/autoapply/backend/internal/enum/companyapplymodeenum"

// UserCompanyPref is one user's own apply mode for a company; the company list is shared,
// so the override changes nothing for other users.
type UserCompanyPref struct {
	BaseModel
	UserId    string
	CompanyId string
	ApplyMode companyapplymodeenum.CompanyApplyMode
}
