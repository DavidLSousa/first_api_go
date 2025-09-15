package auth

import (
	"first_api/pkg/errors"
)

type repository struct {
}

func NewRepository() Repository {
	return &repository{}
}

func (r *repository) Register(dto RegisterDTO) (*AuthResponseDTO, error) {
	if dto.Email == "exists@example.com" {
		return nil, errors.New(409, "Usuário já existe")
	}

	user := AuthResponseDTO{
		Id:       "uuid-1234",
		Username: dto.Username,
		Email:    dto.Email,
		Token:    "mocked-jwt-token",
	}

	return &user, nil
}

func (r *repository) Login(dto LoginDTO) (*AuthResponseDTO, error) {
	if dto.Email != "user@example.com" || dto.Password != "123456" {
		return nil, errors.New(401, "Email ou senha inválidos")
	}

	user := AuthResponseDTO{
		Id:       "uuid-1234",
		Username: "Mock User",
		Email:    dto.Email,
		Token:    "mocked-jwt-token",
	}

	return &user, nil
}

func (r *repository) Logout(userId string) error {
	return nil
}
