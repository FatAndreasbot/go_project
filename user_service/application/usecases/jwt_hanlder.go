package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	domainerrors "github.com/FatAndreasbot/go_project/user_service/domain/errors"
	"github.com/FatAndreasbot/go_project/user_service/domain/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type JWTHandler struct {
	config *models.ConfigOptions
}

func NewJWTHandler(config *models.ConfigOptions) *JWTHandler {
	return &JWTHandler{
		config: config,
	}
}

func (h *JWTHandler) EncodeAccessJWT(ctx context.Context, sessionID uuid.UUID, subData *models.JWTSubjectData) (string, time.Time, error) {
	tokenIssuedAt := time.Now()

	expTime := h.config.GetAccessJWTExpiration()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"jti": sessionID.String(),
		"exp": jwt.NewNumericDate(tokenIssuedAt.Add(expTime)),
		"iat": jwt.NewNumericDate(tokenIssuedAt),
		"sub": subData,
	})

	secret := h.config.GetHS256Secret()

	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", time.Time{}, err
	}
	return signedToken, tokenIssuedAt.Add(expTime), nil
}

func (h *JWTHandler) EncodeRefreshJWT(ctx context.Context, sessionID uuid.UUID) (string, time.Time, error) {
	tokenIssuedAt := time.Now()

	expTime := h.config.GetRefreshJWTExpiration()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ID:        sessionID.String(),
		ExpiresAt: jwt.NewNumericDate(tokenIssuedAt.Add(expTime)),
		IssuedAt:  jwt.NewNumericDate(tokenIssuedAt),
	})

	secret := h.config.GetHS256Secret()

	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", time.Time{}, err
	}
	return signedToken, tokenIssuedAt.Add(expTime), nil
}

func (h *JWTHandler) verifyJWT(ctx context.Context, signedToken string) (jwt.Claims, error) {
	secret := h.config.GetHS256Secret()

	decoded, err := jwt.Parse(
		signedToken,
		func(token *jwt.Token) (any, error) {
			return []byte(secret), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}),
	)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, err
	}

	return decoded.Claims, nil
}

func (h *JWTHandler) DecodeJWT(ctx context.Context, signedToken string) (uuid.UUID, error) {
	decodedClaims, err := h.verifyJWT(ctx, signedToken)
	if err != nil {
		return uuid.Nil, err
	}

	claims, ok := decodedClaims.(jwt.MapClaims)
	if !ok {
		log.Default().Printf("could not cast %v into MapClaims", decodedClaims)
		return uuid.Nil, domainerrors.CastingError
	}

	sessionIDValue, ok := claims["jti"]
	if !ok {
		return uuid.Nil, errors.New("userID not found in token payload")
	}

	sessionIDString, ok := sessionIDValue.(string)
	if !ok {
		return uuid.Nil, domainerrors.CastingError
	}

	sessionID, err := uuid.Parse(sessionIDString)
	if err != nil {
		return uuid.Nil, errors.New("could not parse ID")
	}

	return sessionID, nil
}

func (h *JWTHandler) DecodeAccessJWT(ctx context.Context, signedToken string) (uuid.UUID, *models.JWTSubjectData, error) {
	decodedClaims, err := h.verifyJWT(ctx, signedToken)
	if err != nil {
		return uuid.Nil, nil, err
	}

	claims, ok := decodedClaims.(jwt.MapClaims)
	if !ok {
		log.Default().Printf("could not cast %v into MapClaims", decodedClaims)
		return uuid.Nil, nil, domainerrors.CastingError
	}

	sessionIDValue, ok := claims["jti"]
	if !ok {
		return uuid.Nil, nil, errors.New("userID not found in token payload")
	}

	sessionIDString, ok := sessionIDValue.(string)
	if !ok {
		return uuid.Nil, nil, domainerrors.CastingError
	}

	sessionID, err := uuid.Parse(sessionIDString)
	if err != nil {
		return uuid.Nil, nil, errors.New("could not parse ID")
	}

	subData, ok := claims["sub"]
	if !ok {
		return uuid.Nil, nil, errors.New("subjectdata not found in token payload")
	}
	subJson, err := json.Marshal(subData)
	if err != nil {
		return uuid.Nil, nil, err
	}
	sub := models.JWTSubjectData{}
	if err := json.Unmarshal(subJson, &sub); err != nil {
		return uuid.Nil, nil, err
	}

	return sessionID, &sub, nil
}
