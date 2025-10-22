package repository

import (
	"gorm.io/gorm"
	"user/domain/model"
)

type IUserRepository interface {
	InitTable() error
	FindUserByName(string) (*model.User, error)
	FindUserById(int65 int64) (*model.User, error)
	CreateUser(*model.User) (int64, error)
	DeleteUserById(int64) error
	UpdateUser(*model.User) error
	FindAll() ([]model.User, error)
}

func NewUserRepository(db *gorm.DB) IUserRepository {
	return &UserRepository{db: db}
}

type UserRepository struct {
	db *gorm.DB
}

func (repo *UserRepository) InitTable() error {
	return repo.db.AutoMigrate(&model.User{})
}

func (repo *UserRepository) FindUserByName(name string) (*model.User, error) {
	var user model.User
	if err := repo.db.Where("name = ?", name).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (repo *UserRepository) FindUserById(id int64) (*model.User, error) {
	var user model.User
	if err := repo.db.Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (repo *UserRepository) CreateUser(user *model.User) (int64, error) {
	return user.ID, repo.db.Create(user).Error
}

func (repo *UserRepository) DeleteUserById(id int64) error {
	return repo.db.Delete(&model.User{}, id).Error
}

func (repo *UserRepository) UpdateUser(user *model.User) error {
	return repo.db.Save(user).Error
}

func (repo *UserRepository) FindAll() ([]model.User, error) {
	var users []model.User
	if err := repo.db.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}
