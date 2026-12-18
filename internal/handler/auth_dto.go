package handler

type SignUpRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	Repassword string `json:"repassword"`
}

type SignInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
