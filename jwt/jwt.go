package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTConfig JWT配置
type JWTConfig struct {
	SecretKey        string // 秘钥
	AccessExpireHour int64  // 访问令牌过期小时数
	RefreshExpireDay int64  // 刷新令牌过期天数
}

// CustomClaims 自定义Claims，包含用户核心信息
type CustomClaims struct {
	UserID     uint64 `json:"user_id"`     // 用户ID
	Username   string `json:"username"`    // 用户名
	MemberType int8   `json:"member_type"` // 会员类型
	TokenType  string `json:"token_type"`  // token类型：access/refresh
	jwt.RegisteredClaims
}

// NewJWTConfig 创建默认JWT配置
func NewJWTConfig() *JWTConfig {
	return &JWTConfig{
		SecretKey:        "qianji_secret_key_2026", // 生产环境从配置文件读取
		AccessExpireHour: 2,                        // 访问令牌2小时过期（缩短更安全）
		RefreshExpireDay: 7,                        // 刷新令牌7天过期
	}
}

// GenerateAccessToken 生成访问令牌
func (c *JWTConfig) GenerateAccessToken(userID uint64, username string, memberType int8) (string, error) {
	expireTime := time.Now().Add(time.Hour * time.Duration(c.AccessExpireHour))

	claims := CustomClaims{
		UserID:     userID,
		Username:   username,
		MemberType: memberType,
		TokenType:  "access", // 标记为访问令牌
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expireTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "qianji-api",
			Subject:   "user-access-token",
			ID:        generateJTI(userID), // 唯一ID
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(c.SecretKey))
}

// GenerateRefreshToken 生成刷新令牌
func (c *JWTConfig) GenerateRefreshToken(userID uint64) (string, error) {
	expireTime := time.Now().Add(time.Hour * 24 * time.Duration(c.RefreshExpireDay))

	claims := CustomClaims{
		UserID:    userID,
		TokenType: "refresh", // 标记为刷新令牌
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expireTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "qianji-api",
			Subject:   "user-refresh-token",
			ID:        generateJTI(userID),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(c.SecretKey))
}

// ParseToken 解析并验证令牌
func (c *JWTConfig) ParseToken(tokenString string) (*CustomClaims, error) {
	// 解析token
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名算法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("不支持的签名算法：" + token.Header["alg"].(string))
		}
		return []byte(c.SecretKey), nil
	})

	if err != nil {
		// 细分错误类型
		//if ve, ok := err.(*jwt.ValidationError); ok {
		//	switch {
		//	case ve.Errors&jwt.ValidationErrorExpired != 0:
		//		return nil, errors.New("token已过期")
		//	case ve.Errors&jwt.ValidationErrorInvalidSignature != 0:
		//		return nil, errors.New("token签名无效")
		//	case ve.Errors&jwt.ValidationErrorNotValidYet != 0:
		//		return nil, errors.New("token尚未生效")
		//	default:
		//		return nil, errors.New("token验证失败：" + ve.Error())
		//	}
		//}
		return nil, errors.New("解析token失败：" + err.Error())
	}

	// 验证claims有效性
	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("无效的token")
}

// RefreshAccessToken 通过刷新令牌生成新的访问令牌
func (c *JWTConfig) RefreshAccessToken(refreshToken string) (string, error) {
	// 1. 解析刷新令牌
	claims, err := c.ParseToken(refreshToken)
	if err != nil {
		return "", err
	}

	// 2. 验证token类型
	if claims.TokenType != "refresh" {
		return "", errors.New("无效的刷新令牌类型")
	}

	// 3. 查询用户是否存在（防止用户已注销但令牌未过期）
	// 注：此处需结合业务层查询，这里先返回用户ID，实际使用时补充
	userID := claims.UserID

	// 4. 生成新的访问令牌
	return c.GenerateAccessToken(userID, claims.Username, claims.MemberType)
}

// generateJTI 生成唯一的JWT ID
func generateJTI(userID uint64) string {
	return time.Now().Format("20060102150405") + "_" + string(rune(userID))
}

// ValidateTokenType 验证Token类型
func (c *JWTConfig) ValidateTokenType(tokenString, expectType string) (bool, *CustomClaims) {
	claims, err := c.ParseToken(tokenString)
	if err != nil {
		return false, nil
	}
	return claims.TokenType == expectType, claims
}
