package handlers

import (
    "errors"
    "math"
    "net/http"
    "strconv"
    "strings"

    "gorm.io/gorm"
    "prFlowers/database"
    "prFlowers/models"
)

type AdminHandler struct {
    DB     *gorm.DB
    Orders *database.OrderStore
}

type AdminPageData struct {
    UserName string
    Bouquets []models.Bouquet
    Orders   []models.Order
}

// Панель администратора
func (h *AdminHandler) Page(w http.ResponseWriter, r *http.Request) {
    user, ok := userFromRequest(r)

    if !ok || !user.IsAdmin() {
        http.Error(w, "Доступ запрещён", 403)
        return
    }

    bouquets, err := h.Orders.Bouquets(r.Context())

    if err != nil {
        http.Error(w, "Ошибка загрузки букетов", 500)
        return
    }

    orders, err := h.Orders.All(r.Context())

    if err != nil {
        http.Error(w, "Ошибка загрузки заказов", 500)
        return
    }

    data := AdminPageData{
        UserName: user.Name,
        Bouquets: bouquets,
        Orders:   orders,
    }

    renderPage(w, "templates/admin.html", data)
}

// Добавление букета
func (h *AdminHandler) CreateBouquet(w http.ResponseWriter, r *http.Request) {
    price, ok := readPrice(w, r)

    if !ok {
        return
    }

    bouquet := models.Bouquet{
        Name:        strings.TrimSpace(r.FormValue("name")),
        Description: strings.TrimSpace(r.FormValue("description")),
        Price:       price,
        Image:       strings.TrimSpace(r.FormValue("image")),
        InStock:     r.FormValue("in_stock") == "yes",
    }

    if bouquet.Name == "" || bouquet.Description == "" {
        http.Error(w, "Заполните все поля", 400)
        return
    }

    err := h.DB.WithContext(r.Context()).Create(&bouquet).Error

    if err != nil {
        http.Error(w, "Ошибка добавления букета", 500)
        return
    }

    http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// Изменение цены и наличия букета
func (h *AdminHandler) UpdateBouquet(w http.ResponseWriter, r *http.Request) {
    id, ok := readAdminID(w, r)

    if !ok {
        return
    }

    price, ok := readPrice(w, r)

    if !ok {
        return
    }

    result := h.DB.WithContext(r.Context()).
        Model(&models.Bouquet{}).
        Where("id = ?", id).
        Updates(map[string]interface{}{
            "price":    price,
            "in_stock": r.FormValue("in_stock") == "yes",
        })

    if result.Error != nil {
        http.Error(w, "Ошибка изменения букета", 500)
        return
    }

    if result.RowsAffected == 0 {
        http.Error(w, "Букет не найден", 404)
        return
    }

    http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// Изменение статуса заказа
func (h *AdminHandler) ChangeStatus(w http.ResponseWriter, r *http.Request) {
    id, ok := readAdminID(w, r)

    if !ok {
        return
    }

    var order models.Order

    err := order.SetStatus(
        models.OrderStatus(r.FormValue("status")),
    )

    if err != nil {
        http.Error(w, err.Error(), 400)
        return
    }

    err = h.Orders.UpdateStatus(
        r.Context(), id, order.Status,
    )

    if errors.Is(err, gorm.ErrRecordNotFound) {
        http.Error(w, "Заказ не найден", 404)
        return
    }

    if err != nil {
        http.Error(w, "Ошибка изменения статуса", 500)
        return
    }

    http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// Получение ID из формы
func readAdminID(w http.ResponseWriter, r *http.Request) (uint, bool) {
    id, err := strconv.ParseUint(r.FormValue("id"), 10, 32)

    if err != nil || id == 0 {
        http.Error(w, "Неправильный ID", 400)
        return 0, false
    }

    return uint(id), true
}

// Получение цены из формы
func readPrice(w http.ResponseWriter, r *http.Request) (float64, bool) {
    price, err := strconv.ParseFloat(r.FormValue("price"), 64)

    if err != nil || price <= 0 ||
        math.IsNaN(price) || math.IsInf(price, 0) {

        http.Error(w, "Введите правильную цену", 400)
        return 0, false
    }

    return price, true
}