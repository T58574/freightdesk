package crypto_test

import (
	"bytes"
	"testing"

	"doclogista/backend/internal/crypto"
)

func TestAES256GCM_EncryptDecrypt(t *testing.T) {
	masterKey := "super_secret_master_key_152fz_security_2026"
	svc, err := crypto.NewCipherService(masterKey)
	if err != nil {
		t.Fatalf("Failed to initialize cipher service: %v", err)
	}

	plaintext := []byte("Токен биржи ATI.SU: ati_oauth_v1_secret_token_example")
	ciphertext, err := svc.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encryption failed: %v", err)
	}

	if bytes.Equal(ciphertext, plaintext) {
		t.Fatal("Ciphertext should not equal plaintext")
	}

	decrypted, err := svc.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decryption failed: %v", err)
	}

	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("Decrypted data mismatch: expected '%s', got '%s'", plaintext, decrypted)
	}
}

func TestAES256GCM_UniqueNonces(t *testing.T) {
	svc, _ := crypto.NewCipherService("test_key_random_nonce_verification")
	plaintext := []byte("Паспортные данные водителя: 45 12 890123")

	c1, err := svc.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt 1 failed: %v", err)
	}

	c2, err := svc.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt 2 failed: %v", err)
	}

	// Даже для одинакового открытого текста шифротексты ДОЛЖНЫ быть разными из-за нового Nonce
	if bytes.Equal(c1, c2) {
		t.Fatal("Security vulnerability: identical ciphertexts detected! Nonce is not unique!")
	}
}

func TestAES256GCM_TamperResistance(t *testing.T) {
	svc, _ := crypto.NewCipherService("anti_tamper_key_test")
	plaintext := []byte("Конфиденциальный договор-заявка № 9942")

	ciphertext, err := svc.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encryption failed: %v", err)
	}

	// Нарушаем целостность шифротекста (подмена данных злоумышленником)
	tampered := make([]byte, len(ciphertext))
	copy(tampered, ciphertext)
	tampered[len(tampered)-1] ^= 0xFF // Инвертируем последний байт

	_, err = svc.Decrypt(tampered)
	if err == nil {
		t.Fatal("Expected decryption to fail for tampered ciphertext, but it succeeded!")
	}
	if err != crypto.ErrAuthFailed {
		t.Logf("Decryption correctly rejected tampered ciphertext with: %v", err)
	}
}

func TestDriverPassportPII_Serialization(t *testing.T) {
	svc, _ := crypto.NewCipherService("driver_pii_encryption_key")
	originalPII := &crypto.DriverPassportPII{
		SeriesNumber: "45 12 890123",
		IssueDate:    "12.04.2018",
		DivisionCode: "770-054",
		IssuedBy:     "Отделом УФМС России по району Арбат",
		Registration: "г. Москва, ул. Арбат, д. 10, кв. 42",
		BirthDate:    "15.08.1985",
		BirthPlace:   "г. Казань",
	}

	blob, err := svc.EncryptPassportPII(originalPII)
	if err != nil {
		t.Fatalf("EncryptPassportPII failed: %v", err)
	}

	decryptedPII, err := svc.DecryptPassportPII(blob)
	if err != nil {
		t.Fatalf("DecryptPassportPII failed: %v", err)
	}

	if decryptedPII.SeriesNumber != originalPII.SeriesNumber {
		t.Errorf("SeriesNumber mismatch: %s vs %s", decryptedPII.SeriesNumber, originalPII.SeriesNumber)
	}
	if decryptedPII.Registration != originalPII.Registration {
		t.Errorf("Registration mismatch: %s vs %s", decryptedPII.Registration, originalPII.Registration)
	}
}

func TestStringEncryption(t *testing.T) {
	svc, _ := crypto.NewCipherService("string_test_key")
	secret := "ATI_API_KEY_7426628_a98f7e21"

	b64, err := svc.EncryptString(secret)
	if err != nil {
		t.Fatalf("EncryptString failed: %v", err)
	}

	restored, err := svc.DecryptString(b64)
	if err != nil {
		t.Fatalf("DecryptString failed: %v", err)
	}

	if restored != secret {
		t.Fatalf("Restored string mismatch: got %s, expected %s", restored, secret)
	}
}
