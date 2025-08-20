package usecase

import (
	"errors"
	"fmt"
	"test123/pkg/user"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type userUseCase struct {
	repo      user.Repository
	cache     user.Cache
	publisher user.UserRegisteredPublisher
}

func NewUserUseCase(repo user.Repository, cache user.Cache, publisher user.UserRegisteredPublisher) user.UseCase {
	return &userUseCase{repo: repo, cache: cache, publisher: publisher}
}

func (uc *userUseCase) RegisterUser(user *user.User) error {
	if _, err := uc.repo.GetUserByEmail(user.Email); err == nil {
		return errors.New("user with this email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)
	user.ID = uuid.New().String()

	err = uc.repo.CreateUser(user)
	if err != nil {
		return err
	}

	// Cache the new user
	_ = uc.cache.Set(fmt.Sprintf("user:%s", user.ID), user)

	// Publish user registered event
	_ = uc.publisher.PublishUserRegistered(user.ID)
	return nil
}

func (uc *userUseCase) GetUser(id string) (*user.User, error) {
	// Try to get from cache first
	user := &user.User{}
	err := uc.cache.Get(fmt.Sprintf("user:%s", id), user)
	if err == nil {
		return user, nil
	}

	// If not in cache, get from repository
	user, err = uc.repo.GetUserByID(id)
	if err != nil {
		return nil, err
	}

	// Cache the user for future requests
	_ = uc.cache.Set(fmt.Sprintf("user:%s", user.ID), user)
	return user, nil
}

func (uc *userUseCase) GetAllUsers() ([]*user.User, error) {
	users, err := uc.repo.GetAllUsers()
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (uc *userUseCase) DeleteUser(id string) error {
	// Invalidate cache before deleting from DB
	_ = uc.cache.Delete(fmt.Sprintf("user:%s", id))

	if err := uc.repo.DeleteUser(id); err != nil {
		return err
	}
	return nil
}
