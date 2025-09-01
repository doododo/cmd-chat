package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

// Crypto 加密/解密工具结构体
type Crypto struct {
	key []byte
}

// NewCrypto 创建新的加密实例
func NewCrypto(key string) (*Crypto, error) {
	// AES-256需要32字节密钥
	keyBytes := []byte(key)
	if len(keyBytes) != 32 {
		// 如果密钥长度不足32字节，用0填充
		paddedKey := make([]byte, 32)
		copy(paddedKey, keyBytes)
		keyBytes = paddedKey
	}
	
	return &Crypto{key: keyBytes}, nil
}

// Encrypt 加密消息
func (c *Crypto) Encrypt(plainText string) (string, error) {
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", fmt.Errorf("创建加密块失败: %v", err)
	}

	// 使用GCM模式
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("创建GCM模式失败: %v", err)
	}

	// 创建随机nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("生成nonce失败: %v", err)
	}

	// 加密数据
	cipherText := gcm.Seal(nonce, nonce, []byte(plainText), nil)
	
	// 使用base64编码，便于传输
	return base64.StdEncoding.EncodeToString(cipherText), nil
}

// Decrypt 解密消息
func (c *Crypto) Decrypt(cipherText string) (string, error) {
	// 解码base64
	cipherBytes, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return "", fmt.Errorf("解码base64失败: %v", err)
	}

	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", fmt.Errorf("创建解密块失败: %v", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("创建GCM模式失败: %v", err)
	}

	// 提取nonce
	nonceSize := gcm.NonceSize()
	if len(cipherBytes) < nonceSize {
		return "", fmt.Errorf("密文长度不足")
	}

	nonce := cipherBytes[:nonceSize]
	cipherData := cipherBytes[nonceSize:]

	// 解密数据
	plainText, err := gcm.Open(nil, nonce, cipherData, nil)
	if err != nil {
		return "", fmt.Errorf("解密失败: %v", err)
	}

	return string(plainText), nil
}