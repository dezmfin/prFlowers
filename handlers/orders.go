package handlers

import (
    "context"
    "errors"
    "html/template"
    "log"
    "net/http"
    "strconv"
    "strings"

    "gorm.io/gorm"
    "prFlowers/models"
)

type OrderStore interface {
    ByUser(ctx context.Context, userID uint) ([]models.Order, error)

    Create(ctx context.Context, order *models.Order) error

    Cancel(ctx context.Context, userID uint, orderID uint) error

    Bouquets(ctx context.Context) ([]models.Bouquet, error)

    Bouquet(ctx context.Context, id uint) (models.Bouquet, error)
}

type OrderHandler struct {
    Store OrderStore
}

type OrderPageData struct {
    Orders          []models.Order
    Bouquets        []models.Bouquet
    UserName        string
    SelectedBouquet uint
}

// Отображение личного кабинета
func (h *OrderHandler) Page(w http.ResponseWriter, r *http.Request) {
    user, ok := userFromRequest(r)

    if !ok {
        http.Redirect(w, r, "/login", http.StatusSeeOther)
        return
    }

    if user.IsAdmin() {
        http.Redirect(w, r, "/admin", http.StatusSeeOther)
        return
    }

    if user.Role != models.RoleUser {
        http.Error(w, "Доступ запрещён", 403)
        return
    }

    orders, err := h.Store.ByUser(r.Context(), user.ID)

    if err != nil {
        http.Error(w, "Ошибка загрузки заказов", 500)
        return
    }

    bouquets, err := h.Store.Bouquets(r.Context())

    if err != nil {
        http.Error(w, "Ошибка загрузки букетов", 500)
        return
    }

    bouquetID, _ := strconv.ParseUint(
        r.URL.Query().Get("bouquet_id"), 10, 32,
    )

    data := OrderPageData{
        Orders:          orders,
        Bouquets:        bouquets,
        UserName:        user.Name,
        SelectedBouquet: uint(bouquetID),
    }

    renderPage(w, "templates/orders.html", data)
}

// Создание заказа
func (h *OrderHandler) Save(w http.ResponseWriter, r *http.Request) {
    user, ok := userFromRequest(r)

    if !ok || user.Role != models.RoleUser {
        http.Error(w, "Доступ запрещён", 403)
        return
    }

    bouquetID, err1 := strconv.ParseUint(
        r.FormValue("bouquet_id"), 10, 32,
    )

    quantity, err2 := strconv.Atoi(r.FormValue("quantity"))

    address := strings.TrimSpace(r.FormValue("address"))

    payment := r.FormValue("payment_method")

    if err1 != nil || err2 != nil ||
        bouquetID == 0 || quantity < 1 || address == "" {

        http.Error(w, "Заполните все поля", 400)
        return
    }

    if payment != "cash" && payment != "card" {
        http.Error(w, "Выберите способ оплаты", 400)
        return
    }

    bouquet, err := h.Store.Bouquet(
        r.Context(), uint(bouquetID),
    )

    if err != nil {
        http.Error(w, "Не удалось получить букет", 400)
        return
    }

    if !bouquet.IsAvailable() {
        http.Error(w, "Букета нет в наличии", 400)
        return
    }

    order := models.Order{
        UserID:        user.ID,
        BouquetID:     uint(bouquetID),
        Quantity:      quantity,
		TotalPrice:    bouquet.Price * float64(quantity),
        Address:       address,
        PaymentMethod: payment,
        Status:        models.StatusNew,
    }

    err = h.Store.Create(r.Context(), &order)

    if err != nil {
        http.Error(w, "Ошибка создания заказа", 500)
        return
    }

    http.Redirect(w, r, "/orders", http.StatusSeeOther)
}

// Отмена заказа
func (h *OrderHandler) Delete(w http.ResponseWriter, r *http.Request) {
    user, ok := userFromRequest(r)

    if !ok || user.Role != models.RoleUser {
        http.Error(w, "Доступ запрещён", 403)
        return
    }

    id, err := strconv.ParseUint(r.FormValue("id"), 10, 32)

    if err != nil || id == 0 {
        http.Error(w, "Неправильный ID", 400)
        return
    }

    err = h.Store.Cancel(r.Context(), user.ID, uint(id))

    if errors.Is(err, gorm.ErrRecordNotFound) {
        http.Error(w, "Заказ не найден или его нельзя отменить", 404)
        return
    }

    if err != nil {
        http.Error(w, "Ошибка отмены заказа", 500)
        return
    }

    http.Redirect(w, r, "/orders", http.StatusSeeOther)
}

// Универсальное отображение HTML-страниц
func renderPage[T any](w http.ResponseWriter, filename string, data T) {
    page, err := template.ParseFiles(filename)

    if err != nil {
        http.Error(w, "Ошибка загрузки страницы", 500)
        return
    }

    w.Header().Set("Content-Type", "text/html; charset=utf-8")

    err = page.Execute(w, data)

    if err != nil {
        log.Println(err)
    }
}