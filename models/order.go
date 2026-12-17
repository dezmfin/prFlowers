package models

import "fmt"

type OrderStatus string

const (
    StatusNew       OrderStatus = "new"
    StatusAccepted  OrderStatus = "accepted"
    StatusDelivered OrderStatus = "delivered"
)

type Order struct {
    ID            uint
    UserID        UserID
    BouquetID     uint
    Quantity      int
    TotalPrice    float64
    Address       string
    PaymentMethod string
    Courier       string
    Status        OrderStatus
}

func (o *Order) SetStatus(status OrderStatus) error {
    allowed := map[OrderStatus]bool{
        StatusNew:       true,
        StatusAccepted:  true,
        StatusDelivered: true,
    }

    if !allowed[status] {
        return fmt.Errorf("неправильный статус заказа")
    }

    o.Status = status

    return nil
}