package encrypt

import (
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/8/18 10:50
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 加密算法方法
 *
 */

// MD5 md5加密
func MD5(str string) string {
	hash := md5.Sum([]byte(str))
	md5Str := hex.EncodeToString(hash[:])
	return md5Str
}

// GenPassword 生成密码
func GenPassword(password string, salt string) string {
	// 先把组合转为大写，再MD5
	str := strings.ToUpper(salt + password + salt)
	return MD5(str)
}

// GenRandomStr 生成随机字符串
func GenRandomStr(length int) (string, error) {
	lowercase := "abcdefghijklmnopqrstuvwxyz"
	uppercase := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	numbers := "0123456789"
	special := "!@#$%^&*()_+-=[]{}|;:,.<>?"
	allChars := lowercase + uppercase + numbers + special
	// 确保至少包含每种类型的字符
	password := make([]byte, length)
	// 先确保每种类型至少有一个字符
	if length >= 4 {
		lowerIndex, _ := rand.Int(rand.Reader, big.NewInt(int64(len(lowercase))))
		password[0] = lowercase[lowerIndex.Int64()]

		upperIndex, _ := rand.Int(rand.Reader, big.NewInt(int64(len(uppercase))))
		password[1] = uppercase[upperIndex.Int64()]

		numberIndex, _ := rand.Int(rand.Reader, big.NewInt(int64(len(numbers))))
		password[2] = numbers[numberIndex.Int64()]

		specialIndex, _ := rand.Int(rand.Reader, big.NewInt(int64(len(special))))
		password[3] = special[specialIndex.Int64()]
	}
	// 填充剩余位置
	for i := 4; i < length; i++ {
		index, err := rand.Int(rand.Reader, big.NewInt(int64(len(allChars))))
		if err != nil {
			return "", err
		}
		password[i] = allChars[index.Int64()]
	}
	// 随机打乱密码字符顺序
	for i := range password {
		j, _ := rand.Int(rand.Reader, big.NewInt(int64(len(password))))
		password[i], password[j.Int64()] = password[j.Int64()], password[i]
	}
	return string(password), nil
}

// GenRandomInt 生成随机数
func GenRandomInt(min, max int64) (int64, error) {
	if min >= max {
		return 0, fmt.Errorf("min must be less than max")
	}
	n, err := rand.Int(rand.Reader, big.NewInt(max-min))
	if err != nil {
		return 0, err
	}
	return n.Int64() + min, nil
}
