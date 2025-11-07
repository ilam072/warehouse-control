package dto

type RegisterUser struct {
	Username string `json:"username" validate:"required,min=6,max=64"`
	Password string `json:"password" validate:"required,min=6,max=64"`
}

type LoginUser struct {
	Username string `json:"username" validate:"required,min=6,max=64"`
	Password string `json:"password" validate:"required,min=6,max=64"`
}

type UpdateUserRole struct {
	Role string `json:"role" validate:"required,oneof=admin manager viewer"`
}
