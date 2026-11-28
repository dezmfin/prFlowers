package models

type Bouquet struct {
    ID          uint
    Name        string
    Description string
    Price       float64
    Image       string
    InStock     bool
}

func (b *Bouquet) IsAvailable() bool {
    return b.InStock
} 