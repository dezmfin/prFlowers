package database

import (
    "context"
    "fmt"
    "strings"

    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"
    "prFlowers/models"
)

type UserStore struct {
    DB *gorm.DB
}

// Создание пользователя
func (s *UserStore) Create(ctx context.Context, user *models.User, password string) error {
    if len(password) < 12 || len(password) > 72 {
        return fmt.Errorf("пароль должен содержать от 12 до 72 байт")
    }

    hash, err := bcrypt.GenerateFromPassword(
        []byte(password),
        bcrypt.DefaultCost,
    )

    if err != nil {
        return err
    }

    user.Password = string(hash)
    user.Email = strings.ToLower(strings.TrimSpace(user.Email))

    return s.DB.WithContext(ctx).Create(user).Error
}

// Поиск пользователя по почте
func (s *UserStore) FindByEmail(ctx context.Context, email string) (models.User, error) {
    var user models.User

    email = strings.ToLower(strings.TrimSpace(email))

    err := s.DB.WithContext(ctx).
        Where("email = ?", email).
        First(&user).Error

    return user, err
}

// Поиск пользователя по ID
func (s *UserStore) FindByID(ctx context.Context, id uint) (models.User, error) {
    var user models.User

    err := s.DB.WithContext(ctx).First(&user, id).Error

    return user, err
}

// Проверка пароля
func CheckPassword(user models.User, password string) bool {
    err := bcrypt.CompareHashAndPassword(
        []byte(user.Password),
        []byte(password),
    )

    return err == nil
}