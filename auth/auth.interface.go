package auth

type Service interface {
	Register(dto RegisterDTO) (*AuthResponseDTO, error)
	Login(dto LoginDTO) (*AuthResponseDTO, error)
	Logout(userId string) error
}

type Repository interface {
	Register(dto RegisterDTO) (*AuthResponseDTO, error)
	Login(dto LoginDTO) (*AuthResponseDTO, error)
	Logout(userId string) error
}
