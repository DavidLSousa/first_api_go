package auth

import (
	"first_api/pkg/errors"
)

func RegisterRepository(dto RegisterDTO) (*AuthResponseDTO, error) {
	// Mock: simula verificação de usuário existente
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

func LoginRepository(dto LoginDTO) (*AuthResponseDTO, error) {
	// Mock: simula login incorreto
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

func LogoutRepository(userId string) error {
	// Mock: apenas retorna nil
	return nil
}
