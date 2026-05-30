package core_domain_user

type User struct {
	Id           int
	FullName     string
	Login        string
	PasswordHash string
}

func NewUser(id int, fullName string, login string, passwordHash string) User {
	return User{
		Id:           id,
		FullName:     fullName,
		Login:        login,
		PasswordHash: passwordHash,
	}
}

func NewUserUninitialized(fullName string, login string, passwordHash string) User {
	return NewUser(
		uninitializedID,
		fullName,
		login,
		passwordHash,
	)
}

type UserResponse struct {
	Id       int
	FullName string
	Login    string
}

func NewUserResponse(
	id int,
	fullName string,
	login string,
) UserResponse {
	return UserResponse{
		Id:       id,
		FullName: fullName,
		Login:    login,
	}
}
