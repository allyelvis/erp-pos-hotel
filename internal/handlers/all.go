package handlers

import (
"aenzbi.com/erp-pos-hotel/internal/database"
"github.com/gin-gonic/gin"
)

func Health(c *gin.Context) {
c.JSON(200, gin.H{"status": "running"})
}

func Rooms(c *gin.Context) {
var v interface{}
database.DB.Find(&v)
c.JSON(200, v)
}

func Menu(c *gin.Context) {
var v interface{}
database.DB.Find(&v)
c.JSON(200, v)
}

func Inventory(c *gin.Context) {
var v interface{}
database.DB.Find(&v)
c.JSON(200, v)
}

func Reports(c *gin.Context) {
var revenue float64
database.DB.Table("invoices").Select("sum(amount)").Scan(&revenue)
c.JSON(200, gin.H{"revenue": revenue})
}
