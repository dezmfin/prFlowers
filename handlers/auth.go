package handlers

import (
    "net/http"
    "net/mail"
    "strings"

    "prFlowers/database"
    "prFlowers/models"
)

type AuthHandler struct {
    Users *database.UserStore
}

// Отображение страницы регистрации
func (h *AuthHandler) RegisterPage(w http.ResponseWriter, r *http.Request) {
    renderPage(w, "templates/register.html", "")
}

// Регистрация пользователя
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
    name := strings.TrimSpace(r.FormValue("name"))
    email := strings.TrimSpace(r.FormValue("email"))
    password := r.FormValue("password")

    if name == "" || email == "" || password == "" {
        renderPage(w, "templates/register.html", "Заполните все поля")
        return
    }

    address, err := mail.ParseAddress(email)

    if err != nil || address.Address != email {
        renderPage(w, "templates/register.html", "Введите корректную почту")
        return
    }

    if len(password) < 12 || len(password) > 72 {
        renderPage(w, "templates/register.html", "Пароль должен содержать от 12 до 72 байт")
        return
    }

    user := models.User{
        Name:  name,
        Email: email,
        Role:  models.RoleUser,
    }

    err = h.Users.Create(r.Context(), &user, password)

    if err != nil {
        renderPage(w, "templates/register.html", "Не удалось зарегистрироваться. Возможно, почта уже используется.")
        return
    }

    http.Redirect(w, r, "/login", http.StatusSeeOther)
}