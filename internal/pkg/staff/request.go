package staff

type CreateRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required,min=6"`
	Hospital string `json:"hospital" validate:"required"`
}

type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
	Hospital string `json:"hospital" validate:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
}
