package auth

import "first_api/pkg/errors"

func RegisterService(dto RegisterDTO) (*AuthResponseDTO, *errors.AppError) {
	// Exemplo de regra de negócio: senha mínima
	if len(dto.Password) < 6 {
		return nil, errors.New(400, "Senha deve ter no mínimo 6 caracteres")
	}

	user, err := RegisterRepository(dto)
	if err != nil {
		// Se o repository retornar erro, propaga como AppError
		if appErr, ok := err.(*errors.AppError); ok {
			return nil, appErr
		}
		return nil, errors.New(500, "Erro inesperado ao registrar usuário")
	}

	return user, nil
}

func LoginService(dto LoginDTO) (*AuthResponseDTO, *errors.AppError) {
	if dto.Email == "" || dto.Password == "" {
		return nil, errors.New(400, "Email e senha são obrigatórios")
	}

	user, err := LoginRepository(dto)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return nil, appErr
		}
		return nil, errors.New(500, "Erro inesperado ao realizar login")
	}

	return user, nil
}

func LogoutService(userId string) *errors.AppError {
	if userId == "" {
		return errors.New(401, "Usuário não autenticado")
	}

	err := LogoutRepository(userId)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return appErr
		}
		return errors.New(500, "Erro inesperado ao fazer logout")
	}

	return nil
}
