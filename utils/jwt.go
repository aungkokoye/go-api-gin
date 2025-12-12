package utils


import(
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const jwtSecret = "jwt_secret"

func GenerateToken(id int64, email string) (string, error) {
	claims := jwt.MapClaims{
        "user_id":  id,
		"email":	email,
        "exp":     	time.Now().Add(time.Hour * 2).Unix(), // expires in 2 hours
    }

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(jwtSecret))
}

func ValidateToken (tokenString string) (int64, error) {
	// Remove "Bearer " prefix if present
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")
	tokenString = strings.TrimSpace(tokenString)

	if tokenString == "" {
		return 0, errors.New("empty token")
	}
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		_, ok := t.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(jwtSecret), nil
	})

	if err != nil {
		return 0, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)

	if !ok || !token.Valid {
		return 0, jwt.ErrTokenInvalidClaims
	}

	userIDValue, exists := claims["user_id"]
	if !exists {
		return 0, errors.New("user_id claim not found in token")
	}

	userIDFloat, ok := userIDValue.(float64)
	if !ok {
		return 0, errors.New("user_id claim is not a valid number")
	}

	userID := int64(userIDFloat)
	if userID == 0 {
		return 0, errors.New("user_id in token is 0 - token was generated incorrectly")
	}

	return userID, nil
}