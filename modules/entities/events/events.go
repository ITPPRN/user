package events

type Event interface {
	String() string
}

type MessageUserEvent struct {
	Users []UserEvent `json:"users"`
}

type UserEvent struct {
	ID           uint   `json:"id"`
	Username     string `json:"username"`
	NameTh       string `json:"name_th"`
	NameEn       string `json:"name_en"`
	CompanyID    uint   `json:"company_id"`
	DepartmentID uint   `json:"Department_id"`
	SectionID    uint   `json:"section_id"`
	PositionID   uint   `json:"position_id"`
	Deleted      bool   `json:"deleted"`
}

type MessageCompaniesEvent struct {
	Companies []CompanyEvent `json:"companies"`
}

type CompanyEvent struct {
	ID           uint    `json:"id"`
	Name         string  `json:"name"`
	BranchName   string  `json:"branch_name"`
	BranchNameEn *string `json:"branch_name_en"`
	BranchNo     string  `json:"branch_no"`
	Address      string  `json:"address"`
	Taxid        string  `json:"taxid"`
	Province     *string `json:"province"`
}

type MessageDepartmentEvent struct {
	Departments []DepartmentEvent `json:"departments"`
}

type DepartmentEvent struct {
	ID   uint   `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	Deleted bool `json:"deleted"`
}

type MessageSectionEvent struct {
	Sections []SectionEvent `json:"sections"`
}

type SectionEvent struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Deleted bool `json:"deleted"`
}

type MessagePositionEvent struct {
	Positions []PositionEvent `json:"positions"`
}

type PositionEvent struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
	Deleted bool `json:"deleted"`
}

func (MessageUserEvent) String() string {
	return "autocorp.user.change"
}

func (MessageCompaniesEvent) String() string {
	return "autocorp.company.change"
}

func (MessageDepartmentEvent) String() string {
	return "autocorp.department.change"
}

func (MessageSectionEvent) String() string {
	return "autocorp.section.change"
}

func (MessagePositionEvent) String() string {
	return "autocorp.position.change"
}
