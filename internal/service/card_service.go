package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"time"

	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"

	"bank-api/internal/models"
	"bank-api/internal/repository"
)

type CardService struct {
	cardRepo   *repository.CardRepo
	secretKey  []byte
	hmacSecret []byte
	logger     *logrus.Logger
}

func NewCardService(cardRepo *repository.CardRepo, secretKey, hmacSecret string, logger *logrus.Logger) *CardService {
	return &CardService{
		cardRepo:   cardRepo,
		secretKey:  []byte(secretKey),
		hmacSecret: []byte(hmacSecret),
		logger:     logger,
	}
}

func generateLuhnPAN() string {
	// Генерируем 15 случайных цифр с префиксом Visa (4)
	digits := make([]byte, 15)
	b := make([]byte, 15)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic(err)
	}
	digits[0] = 4
	for i := 1; i < 15; i++ {
		digits[i] = b[i] % 10
	}
	// Вычисляем контрольную цифру по алгоритму Луна
	sum := 0
	for i, d := range digits {
		n := int(d)
		if (15-i)%2 == 0 { // чётные позиции с конца удваиваются
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
	}
	check := (10 - sum%10) % 10
	pan := make([]byte, 16)
	for i, d := range digits {
		pan[i] = '0' + d
	}
	pan[15] = '0' + byte(check)
	return string(pan)
}

func generateCVV() string {
	b := make([]byte, 3)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic(err)
	}
	cvv := make([]byte, 3)
	for i := range cvv {
		cvv[i] = '0' + b[i]%10
	}
	return string(cvv)
}

func encryptAES(data string, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return aesGCM.Seal(nonce, nonce, []byte(data), nil), nil
}

func decryptAES(ciphertext []byte, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := aesGCM.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", errors.New("ciphertext too short")
	}
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plain, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	return string(plain), err
}

func computeHMAC(data string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func (s *CardService) IssueCard(ctx context.Context, userID int) (*models.Card, error) {
	pan := generateLuhnPAN()
	expiry := time.Now().AddDate(3, 0, 0).Format("01/06")
	cvv := generateCVV()

	encPAN, err := encryptAES(pan, s.secretKey)
	if err != nil {
		return nil, err
	}
	encExpiry, err := encryptAES(expiry, s.secretKey)
	if err != nil {
		return nil, err
	}
	hmacPAN := computeHMAC(pan, s.hmacSecret)
	cvvHash, err := bcrypt.GenerateFromPassword([]byte(cvv), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	card := &models.Card{
		UserID:          userID,
		EncryptedNumber: encPAN,
		EncryptedExpiry: encExpiry,
		CVVHash:         string(cvvHash),
		HMAC:            hmacPAN,
	}
	id, err := s.cardRepo.Create(ctx, card)
	if err != nil {
		return nil, err
	}
	card.ID = id
	card.Number = pan
	card.Expiry = expiry
	card.CVV = cvv
	return card, nil
}

func (s *CardService) GetUserCards(ctx context.Context, userID int) ([]models.Card, error) {
	cards, err := s.cardRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range cards {
		number, err := decryptAES(cards[i].EncryptedNumber, s.secretKey)
		if err != nil {
			s.logger.Errorf("failed to decrypt card number for card %d: %v", cards[i].ID, err)
			continue
		}
		expiry, err := decryptAES(cards[i].EncryptedExpiry, s.secretKey)
		if err != nil {
			s.logger.Errorf("failed to decrypt card expiry for card %d: %v", cards[i].ID, err)
			continue
		}
		if computeHMAC(number, s.hmacSecret) != cards[i].HMAC {
			s.logger.Errorf("HMAC mismatch for card %d — possible data tampering", cards[i].ID)
			continue
		}
		cards[i].Number = number
		cards[i].Expiry = expiry
	}
	return cards, nil
}
