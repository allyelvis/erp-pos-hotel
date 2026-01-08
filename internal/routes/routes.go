package routes

import (
"aenzbi.com/erp-pos-hotel/internal/handlers"
"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine) {
r.GET("/", handlers.Health)

api := r.Group("/api")
api.GET("/hotel/rooms", handlers.Rooms)
api.GET("/pos/menu", handlers.Menu)
api.GET("/erp/inventory", handlers.Inventory)
api.GET("/reports", handlers.Reports)
}
