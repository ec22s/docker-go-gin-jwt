package token

import (
  "encoding/json"
  "fmt"
	"io/ioutil"
  "log"
  "os"
	"path/filepath"
  "slices"
  "strconv"
  "strings"
  "time"

  "github.com/golang-jwt/jwt"
  "github.com/gin-gonic/gin"
  "github.com/joho/godotenv"
)

func Generate(payload map[string]any, privateKeyBytes []byte) (string, error) {
  buildClaims(payload)
  token := jwt.New(jwt.SigningMethodRS512)
  claims := token.Claims.(jwt.MapClaims)
	for key, value := range payload {
    claims[key] = value
	}
	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(privateKeyBytes)
  if err != nil {
    return "", err
  }
  return token.SignedString(privateKey)
}

func Validate(c *gin.Context) (map[string]any, error) {
  tokenString := extractTokenString(c)

  // SVにある公開鍵のどれか一つでValidならOkとする
  for _, publicKeyPath := range dirwalk("./publickeys") {
    token, err := parseToken(tokenString, publicKeyPath)
    if err == nil && token.Valid {
      payload, ok := token.Claims.(jwt.MapClaims)
      if !ok {
        return payload, fmt.Errorf("Token is valid but failed to get payload")
      }
      if err := validatePayload(payload); err != nil {
        return payload, err
      }
      return payload, nil
    }
  }
  return nil, fmt.Errorf("Invalid token")
}

func validatePayload(payload map[string]any) error {
  // expがあれば期限内か検証
  if err := validateExp(payload); err != nil {
    return err
  }
  // ユーザ名がリストにあるか検証
  if err := validateUser(payload); err != nil {
    return err
  }
  // それ以外 (iss等) は検証不要
  return nil
}

func validateExp(payload map[string]any) error {
  if payload["exp"] == nil {
    return nil
  }
  exp, ok := payload["exp"].(float64)
  if !ok {
    return fmt.Errorf("exp is not float64")
  }
  expTime := time.Unix(int64(int(exp)), 0)
  // TODO: 型変換を厳密にする
  if time.Now().After(expTime) {
    return fmt.Errorf("token is expired")
  }
  return nil
}

func validateUser(payload map[string]any) error {
  username := payload["user_name"]
  if username == nil {
    return fmt.Errorf("username is nil")
  }
  usernameString, ok := username.(string)
  if !ok {
    return fmt.Errorf("username is not string")
  }
	jsonBytes, err := os.ReadFile("data/usernames.json")
  if err != nil {
    return err
  }
  var usernames []string
	if err := json.Unmarshal(jsonBytes, &usernames); err != nil {
    return err
  }
  if slices.Contains(usernames, usernameString) {
    return nil
  }
  return fmt.Errorf("Invalid username")
}

func buildClaims(payload map[string]any) {
  now := time.Now()

  // リクエストにiatがあり, 値がnilなら現在時刻で更新
	if val, ok := payload["iat"]; ok && val == nil {
    payload["iat"] = now.Unix()
	}

  // リクエストにexpがあり, 値がnilならSVの設定で更新
	if val, ok := payload["exp"]; ok && val == nil {
    if godotenv.Load() != nil {
      log.Fatalf("Error loading .env file")
    }
    tokenLifespan, err := strconv.Atoi(os.Getenv("TOKEN_HOUR_LIFESPAN"))
    if err != nil {
      log.Fatalf("Error loading TOKEN_HOUR_LIFESPAN from .env")
    }
    payload["exp"] = now.Add(time.Hour * time.Duration(tokenLifespan)).Unix()
	}
}

// https://qiita.com/tanksuzuki/items/7866768c36e13f09eedb
func dirwalk(dir string) []string {
	files, err := ioutil.ReadDir(dir)
	if err != nil {
		panic(err)
	}

	var paths []string
	for _, file := range files {
		if file.IsDir() {
			paths = append(paths, dirwalk(filepath.Join(dir, file.Name()))...)
			continue
		}
		paths = append(paths, filepath.Join(dir, file.Name()))
	}
	return paths
}

func extractTokenString(c *gin.Context) string {
  bearToken := c.Request.Header.Get("Authorization")
  strArr := strings.Split(bearToken, " ")
  if len(strArr) == 2 {
    return strArr[1]
  }
  return ""
}

func parseToken(tokenString string, publicKeyPath string) (*jwt.Token, error) {
	publicKeyData, err := os.ReadFile(publicKeyPath)
  if err != nil {
    return nil, err
  }
  token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
    key, err := jwt.ParseRSAPublicKeyFromPEM(publicKeyData)
    if err != nil {
      return "", err
    }
    return key, nil
  })
  if err != nil {
    return nil, err
  }
  return token, nil
}
