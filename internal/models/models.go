package models

import "gorm.io/gorm"

type Branch struct {
gorm.Model
Name string
}

type User struct {
gorm.Model
Username string `gorm:"unique"`
Password string
Role     string
BranchID uint
}

type Room struct {
gorm.Model
Number   string
Type     string
Price    float64
Status   string
BranchID uint
}

type Booking struct {
gorm.Model
GuestName string
RoomID    uint
Total     float64
Status    string
}

type MenuItem struct {
gorm.Model
Name     string
Category string
Price    float64
BranchID uint
}

type Order struct {
gorm.Model
Total    float64
Status   string
BranchID uint
}

type InventoryItem struct {
gorm.Model
Name     string
SKU      string `gorm:"unique"`
Quantity int
Reorder  int
BranchID uint
}

type Invoice struct {
gorm.Model
Amount   float64
Paid     bool
BranchID uint
}
