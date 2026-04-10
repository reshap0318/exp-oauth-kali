package repositories

import "gorm.io/gorm"

type Repositories struct {
	TxManager      *TransactionManager
	User           *UserRepository
	PasswordReset  *PasswordResetRepository
	Application    *ApplicationRepository
	UserApplication *UserApplicationRepository
}

func NewRepositories(db *gorm.DB) (*Repositories, error) {
	txManager := NewTransactionManager(db)
	userRepo := NewUserRepository(db)
	passwordResetRepo := NewPasswordResetRepository(db)
	applicationRepo := NewApplicationRepository(db)
	userApplicationRepo := NewUserApplicationRepository(db)

	return &Repositories{
		TxManager:       txManager,
		User:            userRepo,
		PasswordReset:   passwordResetRepo,
		Application:     applicationRepo,
		UserApplication: userApplicationRepo,
	}, nil
}
