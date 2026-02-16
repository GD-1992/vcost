package crypto

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// BcryptCost bcrypt加密成本（推荐12，值越大越安全但耗时越长）
const BcryptCost = 12

// EncryptPassword 加密密码
// password: 原始密码
// return: 加密后的密码字符串/错误
func EncryptPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("密码不能为空")
	}
	// 生成加密哈希
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// VerifyPassword 验证密码
// hashedPassword: 加密后的密码
// password: 原始密码
// return: 是否验证通过
func VerifyPassword(hashedPassword, password string) bool {
	if hashedPassword == "" || password == "" {
		return false
	}
	// 对比密码
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// CheckPasswordStrength 检查密码强度（可选）
// 密码要求：至少8位，包含字母+数字
func CheckPasswordStrength(password string) bool {
	if len(password) < 8 {
		return false
	}
	hasLetter := false
	hasNumber := false
	for _, c := range password {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			hasLetter = true
		} else if c >= '0' && c <= '9' {
			hasNumber = true
		}
	}
	return hasLetter && hasNumber
}
