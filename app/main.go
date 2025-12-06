package main

import (
  "go_gin_jwt/controllers"

  "github.com/gin-gonic/gin"
)

func main() {
  router := gin.Default()
  public := router.Group("/api")
  public.POST("/generate", controllers.Generate)
  public.POST("/validate", controllers.Validate)
  router.Run(":80")
}
