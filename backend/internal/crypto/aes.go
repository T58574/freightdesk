package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

var (
	ErrInvalidCiphertext = errors.New("crypto: ciphertext too short or corrupted")
	ErrAuthFailed        = errors.New("crypto: authentication failed (tampered data)")
	ErrEmptyData         = errors.New("crypto: empty plaintext")
)

// CipherService предоставляет методы симметричного шифрования AES-256-GCM
type CipherService struct {
	key [32]byte
}

// NewCipherService инициализирует сервис шифрования.
// Если мастер-ключ меньше или больше 32 байт, применяется SHA-256 для деривации ровно 256-битного ключа.
func NewCipherService(masterKey string) (*CipherService, error) {
	if masterKey == "" {
		return nil, errors.New("crypto: master key cannot be empty")
	}

	keyHash := sha256.Sum256([]byte(masterKey))
	return &CipherService{key: keyHash}, nil
}

// Encrypt шифрует открытые данные алгоритмом AES-256-GCM с уникальным 12-байтным Nonce.
// Формат результата: [12 байт Nonce] + [Шифротекст + 16 байт GCM Auth Tag]
func (c *CipherService) Encrypt(plaintext []byte) ([]byte, error) {
	if len(plaintext) == 0 {
		return nil, ErrEmptyData
	}

	block, err := aes.NewCipher(c.key[:])
	if err != nil {
		return nil, fmt.Errorf("crypto: cipher creation failed: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("crypto: gcm mode creation failed: %w", err)
	}

	// 12-байтовый Nonce генерируется криптографически стойким генератором для КАЖДОГО вызова
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("crypto: nonce generation failed: %w", err)
	}

	// gcm.Seal упаковывает nonce в префикс и прикрепляет auth tag в конец
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// Decrypt расшифровывает и валидирует подлинность данных AES-256-GCM.
func (c *CipherService) Decrypt(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(c.key[:])
	if err != nil {
		return nil, fmt.Errorf("crypto: cipher creation failed: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("crypto: gcm mode creation failed: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize+gcm.Overhead() {
		return nil, ErrInvalidCiphertext
	}

	nonce, actualCiphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, actualCiphertext, nil)
	if err != nil {
		return nil, ErrAuthFailed
	}

	return plaintext, nil
}

// EncryptString шифрует строку и возвращает Base64-представление
func (c *CipherService) EncryptString(plaintext string) (string, error) {
	encrypted, err := c.Encrypt([]byte(plaintext))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// DecryptString расшифровывает Base64-строку
func (c *CipherService) DecryptString(b64Ciphertext string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(b64Ciphertext)
	if err != nil {
		return "", fmt.Errorf("crypto: invalid base64 string: %w", err)
	}
	decrypted, err := c.Decrypt(raw)
	if err != nil {
		return "", err
	}
	return string(decrypted), nil
}

// DriverPassportPII структура чувствительных паспортных данных водителя (152-ФЗ)
type DriverPassportPII struct {
	SeriesNumber string `json:"series_number"` // "45 12 890123"
	IssueDate    string `json:"issue_date"`    // "12.04.2018"
	DivisionCode string `json:"division_code"` // "770-054"
	IssuedBy     string `json:"issued_by"`     // "ГУ МВД России по г. Москве"
	Registration string `json:"registration"`  // "г. Москва, ул. Ленина, д. 5, кв. 10"
	BirthDate    string `json:"birth_date"`    // "15.08.1985"
	BirthPlace   string `json:"birth_place"`   // "г. Казань"
}

// EncryptPassportPII сериализует и шифрует структуру ПДн в один зашифрованный бинарный блоб
func (c *CipherService) EncryptPassportPII(pii *DriverPassportPII) ([]byte, error) {
	data, err := json.Marshal(pii)
	if err != nil {
		return nil, fmt.Errorf("crypto: failed to marshal PII: %w", err)
	}
	return c.Encrypt(data)
}

// DecryptPassportPII расшифровывает и десериализует блоб в структуру ПДн
func (c *CipherService) DecryptPassportPII(blob []byte) (*DriverPassportPII, error) {
	data, err := c.Decrypt(blob)
	if err != nil {
		return nil, err
	}
	var pii DriverPassportPII
	if err := json.Unmarshal(data, &pii); err != nil {
		return nil, fmt.Errorf("crypto: failed to marshal PII: %w", err)
	}
	return &pii, nil
}
