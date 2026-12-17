package handlers

import (
    "context"
    "html/template"
    "log"
    "net/http"
    "strconv"
    "strings"

    "prFlowers/models"
)

// Интерфейс для работы с базой данных
type OrderStore interface {
    Create(ctx context.Context, order *models.Order) error
    All(ctx context.Context) ([]models.Order, error)
    Find(ctx context.Context, id uint) (models.Order, error)
    Update(ctx context.Context, order *models.Order) error
    Delete(ctx context.Context, id uint) error
    Bouquets(ctx context.Context) ([]models.Bouquet, error)
    Bouquet(ctx context.Context, id uint) (models.Bouquet, error)
}

type OrderHandler struct {
    Store OrderStore
}

// Данные для HTML-страницы
type OrderPageData struct {
    Orders   []models.Order
    Bouquets []models.Bouquet
    Order    models.Order
}

// Отображение страницы заказов
func (h *OrderHandler) Page(w http.ResponseWriter, r *http.Request) {
    orders, err := h.Store.All(r.Context())

    if err != nil {
        http.Error(w, "Ошибка загрузки заказов", 500)
        return
    }

    bouquets, err := h.Store.Bouquets(r.Context())

    if err != nil {
        http.Error(w, "Ошибка загрузки букетов", 500)
        return
    }

    order := models.Order{
        Quantity: 1,
        Status: models.StatusNew,
    }

    // Выбор букета из каталога
    bouquetID, _ := strconv.ParseUint(
        r.URL.Query().Get("bouquet_id"), 10, 32,
    )

    order.BouquetID = uint(bouquetID)

    // Получение заказа при редактировании
    edit := r.URL.Query().Get("edit")

    if edit != "" {
        id, err := strconv.ParseUint(edit, 10, 32)

        if err != nil || id == 0 {
            http.Error(w, "Неправильный ID", 400)
            return
        }

        order, err = h.Store.Find(r.Context(), uint(id))

        if err != nil {
            http.Error(w, "Не удалось получить заказ", 500)
            return
        }
    }

    data := OrderPageData{
        Orders: orders,
        Bouquets: bouquets,
        Order: order,
    }

    renderPage(w, "templates/orders.html", data)
}

// Создание или изменение заказа
func (h *OrderHandler) Save(w http.ResponseWriter, r *http.Request) {
    err := r.ParseForm()

    if err != nil {
        http.Error(w, "Ошибка формы", 400)
        return
    }

    bouquetID, err1 := strconv.ParseUint(r.FormValue("bouquet_id"), 10, 32)
    quantity, err2 := strconv.Atoi(r.FormValue("quantity"))
    address := strings.TrimSpace(r.FormValue("address"))
    payment := r.FormValue("payment_method")

    if err1 != nil || err2 != nil || bouquetID == 0 || quantity < 1 || address == "" {
        http.Error(w, "Заполните все поля", 400)
        return
    }

    if payment != "cash" && payment != "card" {
        http.Error(w, "Выберите способ оплаты", 400)
        return
    }

    bouquet, err := h.Store.Bouquet(r.Context(), uint(bouquetID))

    if err != nil {
        http.Error(w, "Не удалось получить букет", 400)
        return
    }

    if !bouquet.IsAvailable() {
        http.Error(w, "Букета нет в наличии", 400)
        return
    }

    order := models.Order{
        Status: models.StatusNew,
    }

    // Если указан ID, редактируем существующий заказ
    if r.FormValue("id") != "" {
        id, err := strconv.ParseUint(r.FormValue("id"), 10, 32)

        if err != nil || id == 0 {
            http.Error(w, "Неправильный ID", 400)
            return
        }

        order, err = h.Store.Find(r.Context(), uint(id))

        if err != nil {
            http.Error(w, "Не удалось получить заказ", 500)
            return
        }

        err = order.SetStatus(
            models.OrderStatus(r.FormValue("status")),
        )

        if err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
    }

    order.BouquetID = uint(bouquetID)
    order.Quantity = quantity
    order.Address = address
    order.PaymentMethod = payment

    if order.ID == 0 {
        err = h.Store.Create(r.Context(), &order)
    } else {
        err = h.Store.Update(r.Context(), &order)
    }

    if err != nil {
        http.Error(w, "Ошибка сохранения заказа", 500)
        return
    }

    http.Redirect(w, r, "/orders", http.StatusSeeOther)
}

// Удаление заказа
func (h *OrderHandler) Delete(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.ParseUint(r.FormValue("id"), 10, 32)

    if err != nil || id == 0 {
        http.Error(w, "Неправильный ID", 400)
        return
    }

    err = h.Store.Delete(r.Context(), uint(id))

    if err != nil {
        http.Error(w, "Ошибка удаления", 500)
        return
    }

    http.Redirect(w, r, "/orders", http.StatusSeeOther)
}

// Универсальная функция отображения HTML-страниц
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