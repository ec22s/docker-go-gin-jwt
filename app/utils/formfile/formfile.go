package formfile

import (
  "io/ioutil"

  "github.com/gin-gonic/gin"
)

func GetContent(c *gin.Context, propertyName string) ([]byte, error) {
  data, _, err := c.Request.FormFile(propertyName)
  if err != nil {
		return nil, err
  }
  bytes, err := ioutil.ReadAll(data)
  if err != nil {
		return nil, err
  }
  return bytes, nil
}
