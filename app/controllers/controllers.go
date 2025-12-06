package controllers

import (
  "encoding/json"
  "go_gin_jwt/utils/formfile"
  "go_gin_jwt/utils/token"
  "net/http"

  "github.com/gin-gonic/gin"
)

func Generate(c *gin.Context) {
  var payload map[string]any
  jsonBytes, err := formfile.GetContent(c, "json")
  if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "getJSONBytes: " + err.Error()})
		return
  }
	if err := json.Unmarshal(jsonBytes, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "parsePayload: " + err.Error()})
		return
	}

  pemBytes, err := formfile.GetContent(c, "pem")
  if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "getPEMBytes: " + err.Error()})
		return
  }

	token, err := token.Generate(payload, pemBytes)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "GenerateToken: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

func Validate(c *gin.Context) {
  payload, err := token.Validate(c)
  if err != nil {
    c.JSON(http.StatusUnauthorized, gin.H{
      "payload": payload, "valid": false, "error": err.Error(),
    })
		return
  }
	c.JSON(http.StatusOK, gin.H{
    "payload": payload, "valid": true,
  })
}
