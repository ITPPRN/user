package models



type UserInfo struct {
	UserId   string   `json:"userId"`
	UserName string   `json:"userName"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Role     []string `json:"role"`
}