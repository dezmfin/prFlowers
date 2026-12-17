package handlers

import (
    "crypto/rand"
    "encoding/hex"
    "net/http"
    "sync"
    "time"
)

type Session struct {
    UserID    uint
    ExpiresAt time.Time
}

var sessions = map[string]Session{}
var sessionsMu sync.Mutex

// Создание сессии
func startSession(w http.ResponseWriter, r *http.Request, userID uint) error {
    var bytes [32]byte

    _, err := rand.Read(bytes[:])

    if err != nil {
        return err
    }

    token := hex.EncodeToString(bytes[:])
    expires := time.Now().Add(24 * time.Hour)

    sessionsMu.Lock()

    oldCookie, err := r.Cookie("flower_session")

    if err == nil {
        delete(sessions, oldCookie.Value)
    }

    sessions[token] = Session{
        UserID:    userID,
        ExpiresAt: expires,
    }

    sessionsMu.Unlock()

    http.SetCookie(w, &http.Cookie{
        Name:     "flower_session",
        Value:    token,
        Path:     "/",
        Expires:  expires,
        HttpOnly: true,
        Secure:   r.TLS != nil,
        SameSite: http.SameSiteStrictMode,
    })

    return nil
}

// Получение ID авторизованного пользователя
func currentUserID(r *http.Request) (uint, bool) {
    cookie, err := r.Cookie("flower_session")

    if err != nil {
        return 0, false
    }

    sessionsMu.Lock()
    defer sessionsMu.Unlock()

    session, ok := sessions[cookie.Value]

    if !ok || time.Now().After(session.ExpiresAt) {
        delete(sessions, cookie.Value)
        return 0, false
    }

    return session.UserID, true
}

// Завершение сессии
func endSession(w http.ResponseWriter, r *http.Request) {
    cookie, err := r.Cookie("flower_session")

    if err == nil {
        sessionsMu.Lock()
        delete(sessions, cookie.Value)
        sessionsMu.Unlock()
    }

    http.SetCookie(w, &http.Cookie{
        Name:     "flower_session",
        Value:    "",
        Path:     "/",
        MaxAge:   -1,
        HttpOnly: true,
        Secure:   r.TLS != nil,
        SameSite: http.SameSiteStrictMode,
    })
}