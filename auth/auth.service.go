package auth

import "first_api/pkg/errors"

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{
		repo: repo,
	}
}

func (s *service) Register(dto RegisterDTO) (*AuthResponseDTO, error) {
	if len(dto.Password) < 6 {
		return nil, errors.New(400, "Senha deve ter no mínimo 6 caracteres")
	}

	user, err := s.repo.Register(dto)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return nil, appErr
		}
		return nil, errors.New(500, "Erro inesperado ao registrar usuário")
	}

	return user, nil
}

func (s *service) Login(dto LoginDTO) (*AuthResponseDTO, error) {
	if dto.Email == "" || dto.Password == "" {
		return nil, errors.New(400, "Email e senha são obrigatórios")
	}

	user, err := s.repo.Login(dto)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return nil, appErr
		}
		return nil, errors.New(500, "Erro inesperado ao realizar login")
	}

	return user, nil
}

func (s *service) Logout(userId string) error {
	if userId == "" {
		return errors.New(401, "Usuário não autenticado")
	}

	err := s.repo.Logout(userId)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return appErr
		}
		return errors.New(500, "Erro inesperado ao fazer logout")
	}

	return nil
}
