package services

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"joplin-backend/constants"
	"joplin-backend/dtos"
	"joplin-backend/models"
	"joplin-backend/repositories"
	"joplin-backend/utils"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

type AuthService interface {
	GetUserInfo(accessToken string) (*dtos.GoogleUserInfo, error)
	ProcessGoogleUser(userInfo *dtos.GoogleUserInfo, token *oauth2.Token) (*models.User, error)
	GenerateJWT(user *models.User) (string, time.Time, error)
}

type authService struct {
	userRepo repositories.UserRepository
}

func NewAuthService(userRepo repositories.UserRepository) AuthService {
	return &authService{
		userRepo: userRepo,
	}
}

func (s *authService) GetUserInfo(accessToken string) (*dtos.GoogleUserInfo, error) {
	userInfoEndpoint := "https://www.googleapis.com/oauth2/v2/userinfo"

	req, err := http.NewRequest("GET", userInfoEndpoint, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info: status %d", resp.StatusCode)
	}

	var userInfo dtos.GoogleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, err
	}

	return &userInfo, nil
}

func (s *authService) ProcessGoogleUser(userInfo *dtos.GoogleUserInfo, token *oauth2.Token) (*models.User, error) {
	var encryptKey64 = os.Getenv("ENCRYPTION_SECRET_KEY")
	key, err := base64.StdEncoding.DecodeString(encryptKey64)

	accessTokenEncrypt, err := utils.EncryptAccessToken(token.AccessToken, key)
	if err != nil {
		return nil, err
	}

	existingUser, err := s.userRepo.GetByGoogleID(userInfo.ID)
	if err == nil {
		existingUser.Name = userInfo.Name
		existingUser.Email = userInfo.Email
		existingUser.RefreshToken = token.RefreshToken
		existingUser.AccessToken = accessTokenEncrypt
		existingUser.Expiry = token.Expiry
		if err := s.userRepo.Update(existingUser); err != nil {
			return nil, err
		}
		return existingUser, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	existingUser, err = s.userRepo.GetByEmail(userInfo.Email)
	if err == nil {
		existingUser.GoogleID = userInfo.ID
		existingUser.Name = userInfo.Name
		existingUser.RefreshToken = token.RefreshToken
		existingUser.AccessToken = accessTokenEncrypt
		existingUser.Expiry = token.Expiry
		if err := s.userRepo.Update(existingUser); err != nil {
			return nil, err
		}
		return existingUser, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	newUser := &models.User{
		GoogleID:     userInfo.ID,
		Email:        userInfo.Email,
		Name:         userInfo.Name,
		RefreshToken: token.RefreshToken,
		AccessToken:  accessTokenEncrypt,
		Expiry:       token.Expiry,
	}

	if err := s.userRepo.Create(newUser); err != nil {
		return nil, err
	}

	return newUser, nil
}

func (s *authService) GenerateJWT(user *models.User) (string, time.Time, error) {
	expTime := time.Now().Add(time.Hour * 24)

	claims := dtos.Claims{
		UserID:   strconv.FormatUint(uint64(user.ID), 10),
		GoogleID: user.GoogleID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	JWTSecretKey := []byte(os.Getenv(constants.JWT_SECRET_KEY))
	tokenString, err := token.SignedString(JWTSecretKey)
	if err != nil {
		return "", time.Now(), err
	}

	return tokenString, expTime, nil
}
