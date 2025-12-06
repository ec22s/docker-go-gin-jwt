#!/bin/sh

cd /app
go mod init go_gin_jwt
go install github.com/air-verse/air@latest
go get -u \
  github.com/gin-gonic/gin \
  golang.org/x/crypto \
  github.com/joho/godotenv \
  github.com/golang-jwt/jwt \
  && go mod tidy
air
