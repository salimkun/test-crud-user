package repository

import (
	"test123/pkg/user"

	"gorm.io/gorm"
)

type postgresUserRepository struct {
	db *gorm.DB
}

func NewPostgresUserRepository(db *gorm.DB) user.Repository {
	// Auto-migrate the User model
	err := db.AutoMigrate(&user.User{})
	if err != nil {
		// Handle the error appropriately, e.g., log it or panic
		panic("Failed to auto-migrate User model: " + err.Error())
	}

	return &postgresUserRepository{db: db}
}

func (r *postgresUserRepository) CreateUser(user *user.User) error {
	return r.db.Create(user).Error
}

func (r *postgresUserRepository) GetUserByID(id string) (*user.User, error) {
	var u user.User
	if err := r.db.Where("id = ?", id).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *postgresUserRepository) GetUserByEmail(email string) (*user.User, error) {
	var u user.User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *postgresUserRepository) GetAllUsers() ([]*user.User, error) {
	var users []*user.User
	if err := r.db.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *postgresUserRepository) DeleteUser(id string) error {
	return r.db.Delete(&user.User{}, "id = ?", id).Error
}
