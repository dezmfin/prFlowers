package models

type UserID = uint

type User struct {
    ID       UserID
    Name     string
    Email    string
    Password string
    Role     string
}

func (u *User) IsAdmin() bool {
    return u.Role == "admin"
}