package user

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Repository interface {
	CreateUser(user *User) error
	GetUserByID(id string) (*User, error)
	GetUserByEmail(email string) (*User, error)
	GetAllUsers() ([]*User, error)
	DeleteUser(id string) error
}

type UseCase interface {
	RegisterUser(user *User) error
	GetUser(id string) (*User, error)
	GetAllUsers() ([]*User, error)
	DeleteUser(id string) error
}

type Cache interface {
	Set(key string, value interface{}) error
	Get(key string, dest interface{}) error
	Delete(key string) error
}

type UserRegisteredPublisher interface {
	PublishUserRegistered(userID string) error
}
