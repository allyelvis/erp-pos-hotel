package auth

import (
"time"

"github.com/golang-jwt/jwt/v5"
)

var Secret = []byte("CHANGE_ME")

func Token(userID uint, role string) (string, error) {
claims := jwt.MapClaims{
"uid":  userID,
"role": role,
"exp":  time.Now().Add(24 * time.Hour).Unix(),
}
return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(Secret)
}
