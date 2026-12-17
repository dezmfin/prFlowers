package models

type UserID = uint

const (
    RoleUser  = "user"
    RoleAdmin = "admin"
)

type User struct {
    ID       UserID
    Name     string
    Email    string `gorm:"uniqueIndex"`
    Password string
    Role     string
}

func (u *User) IsAdmin() bool {
    return u.Role == RoleAdmin
}