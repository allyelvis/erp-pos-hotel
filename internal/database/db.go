package database

import (
"log"
"os"

"aenzbi.com/erp-pos-hotel/internal/models"
"gorm.io/driver/postgres"
"gorm.io/driver/sqlite"
"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
var err error
dsn := os.Getenv("DATABASE_URL")

if dsn != "" {
DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
} else {
DB, err = gorm.Open(sqlite.Open("app.db"), &gorm.Config{})
}

if err != nil {
log.Fatal(err)
}

DB.AutoMigrate(
&models.Branch{},
&models.User{},
&models.Room{},
&models.Booking{},
&models.MenuItem{},
&models.Order{},
&models.InventoryItem{},
&models.Invoice{},
)
}
