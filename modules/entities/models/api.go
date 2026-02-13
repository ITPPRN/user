package models

type UserInfo struct {
	UserId   string   `json:"userId"`
	UserName string   `json:"userName"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Role     []string `json:"role"`
}

type UserResponse struct {
	ID           uint   `json:"id"`
	Username     string `json:"username"`
	NameTh       string `json:"name_th"`
	NameEn       string `json:"name_en"`
	CompanyID    uint   `json:"company_id"`
	DepartmentID uint   `json:"department_id"`
	SectionID    uint   `json:"section_id"`
	PositionID   uint   `json:"position_id"`
}


type ResponseError struct {
	Message    string `json:"message"`
	Status     string `json:"status"`
	StatusCode int    `json:"statusCode"`
}

type ResponseData struct {
	Message    string      `json:"message"`
	Status     string      `json:"status"`
	StatusCode int         `json:"statusCode"`
	Data       interface{} `json:"data"`
}