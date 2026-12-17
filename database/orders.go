package database

import (
    "context"

    "gorm.io/gorm"
    "prFlowers/models"
)

type OrderStore struct {
    DB *gorm.DB
}

// Создание заказа
func (s *OrderStore) Create(ctx context.Context, order *models.Order) error {
    return s.DB.WithContext(ctx).Create(order).Error
}

// Получение всех заказов
func (s *OrderStore) All(ctx context.Context) ([]models.Order, error) {
    var orders []models.Order

    err := s.DB.WithContext(ctx).Find(&orders).Error

    return orders, err
}

// Получение одного заказа
func (s *OrderStore) Find(ctx context.Context, id uint) (models.Order, error) {
    var order models.Order

    err := s.DB.WithContext(ctx).First(&order, id).Error

    return order, err
}

// Изменение заказа
func (s *OrderStore) Update(ctx context.Context, order *models.Order) error {
    return s.DB.WithContext(ctx).Model(order).
        Select("BouquetID", "Quantity", "Address", "PaymentMethod", "Status").
        Updates(order).Error
}

// Удаление заказа
func (s *OrderStore) Delete(ctx context.Context, id uint) error {
    return s.DB.WithContext(ctx).Delete(&models.Order{}, id).Error
}

// Получение всех букетов
func (s *OrderStore) Bouquets(ctx context.Context) ([]models.Bouquet, error) {
    var bouquets []models.Bouquet

    err := s.DB.WithContext(ctx).Find(&bouquets).Error

    return bouquets, err
}

// Получение одного букета
func (s *OrderStore) Bouquet(ctx context.Context, id uint) (models.Bouquet, error) {
    var bouquet models.Bouquet

    err := s.DB.WithContext(ctx).First(&bouquet, id).Error

    return bouquet, err
}