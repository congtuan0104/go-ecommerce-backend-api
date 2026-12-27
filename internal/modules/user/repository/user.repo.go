package repository

type IUserRepository interface {
	GetUserByEmail(email string) bool
}

type userRepository struct{}

func NewUserRepo() IUserRepository {
	return &userRepository{}
}

// GetUserByEmail implements [IUserRepository].
func (u *userRepository) GetUserByEmail(email string) bool {
	return true
}
