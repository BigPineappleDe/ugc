package jwt

import (
	"errors"
	"strconv"
	"time"
	"ugc/api/internal/pkg/config"

	jwt2 "github.com/golang-jwt/jwt/v5"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/8/12 21:22
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: JWT库
 *
 */

// Claims 自定义 JWT 载荷
type Claims struct {
	UserID int64 `json:"user_id"`
	jwt2.RegisteredClaims
}

func getJwtSecretKey() []byte {
	return []byte(config.GetConfig().Server.Name)
}

// GenToken 生成 JWT
func GenToken(userId int64, expireDuration time.Duration) (string, error) {
	claims := &Claims{
		UserID: userId,
		RegisteredClaims: jwt2.RegisteredClaims{
			ExpiresAt: jwt2.NewNumericDate(time.Now().Add(expireDuration)),
			IssuedAt:  jwt2.NewNumericDate(time.Now()),
			NotBefore: jwt2.NewNumericDate(time.Now()),
			Issuer:    config.GetConfig().Server.Name,
			Subject:   strconv.FormatInt(userId, 10),
		},
	}
	token := jwt2.NewWithClaims(jwt2.SigningMethodHS256, claims)
	return token.SignedString(getJwtSecretKey())
}

// ParseToken 解析 JWT
func ParseToken(tokenStr string) (*Claims, error) {
	token, err := jwt2.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt2.Token) (interface{}, error) {
		return getJwtSecretKey(), nil
	})
	if err != nil {
		if errors.Is(err, jwt2.ErrTokenExpired) {
			return nil, errors.New("token expired")
		}
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}

// RefreshToken 刷新 Token
func RefreshToken(oldToken string, expireDuration time.Duration) (string, error) {
	claims, err := ParseToken(oldToken)
	if err != nil {
		return "", err
	}
	// 重新生成新 token
	return GenToken(claims.UserID, expireDuration)
}
