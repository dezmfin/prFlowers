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
// Отображение страницы входа
func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
    renderPage(w, "templates/login.html", "")
}

// Вход в аккаунт
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
    email := r.FormValue("email")
    password := r.FormValue("password")

    user, err := h.Users.FindByEmail(r.Context(), email)

    if err != nil || !database.CheckPassword(user, password) {
        renderPage(w, "templates/login.html", "Неверная почта или пароль")
        return
    }

    err = startSession(w, r, user.ID)

    if err != nil {
        http.Error(w, "Ошибка создания сессии", 500)
        return
    }

    if user.IsAdmin() {
        http.Redirect(w, r, "/admin", http.StatusSeeOther)
    } else {
        http.Redirect(w, r, "/orders", http.StatusSeeOther)
    }
}

// Выход из аккаунта
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
    endSession(w, r)

    http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// Переход в личный кабинет
func (h *AuthHandler) Account(w http.ResponseWriter, r *http.Request) {
    user, ok := userFromRequest(r)

    if !ok {
        http.Redirect(w, r, "/login", http.StatusSeeOther)
        return
    }

    if user.IsAdmin() {
        http.Redirect(w, r, "/admin", http.StatusSeeOther)
        return
    }

    if user.Role == models.RoleUser {
        http.Redirect(w, r, "/orders", http.StatusSeeOther)
        return
    }

    http.Error(w, "Доступ запрещён", 403)
}