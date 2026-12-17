package handlers

import (
    "context"
    "net/http"

    "prFlowers/models"
)

type userKey struct{}

// Получение текущего пользователя
func userFromRequest(r *http.Request) (models.User, bool) {
    user, ok := r.Context().Value(userKey{}).(models.User)

    return user, ok
}

// Проверка авторизации
func (h *AuthHandler) RequireLogin(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        id, ok := currentUserID(r)

        if !ok {
            http.Redirect(w, r, "/login", http.StatusSeeOther)
            return
        }

        user, err := h.Users.FindByID(r.Context(), id)

        if err != nil {
            endSession(w, r)

            http.Redirect(w, r, "/login", http.StatusSeeOther)
            return
        }

        ctx := context.WithValue(r.Context(), userKey{}, user)

        next(w, r.WithContext(ctx))
    }
}

// Проверка прав администратора
func (h *AuthHandler) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
    return h.RequireLogin(func(w http.ResponseWriter, r *http.Request) {
        user, ok := userFromRequest(r)

        if !ok || !user.IsAdmin() {
            http.Error(w, "Доступ запрещён", http.StatusForbidden)
            return
        }

        next(w, r)
    })
}

// Защита HTML-форм от запросов с других сайтов
func ProtectForms(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Method == http.MethodPost {
            origin := r.Header.Get("Origin")

            if origin != "http://"+r.Host ||
                (r.Host != "localhost:8080" && r.Host != "127.0.0.1:8080") {
                http.Error(w, "Запрос запрещён", http.StatusForbidden)
                return
            }
        }

        next.ServeHTTP(w, r)
    })
}