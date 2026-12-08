package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/MarioR10/Proyecto-Go/internal/auth/domain"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func TestNewAuthService(t *testing.T) {

	invalidCost := bcrypt.MaxCost + 1
	test := []struct {
		name    string
		cost    int
		wantErr error
		issuer  TokenIssuer
	}{
		{
			//Con este test comprobamos que: 1. El constructor termina sin error y devuelve un servicio
			// que el hash corresponde al texto de referencia
			//el costo del hash coincide con el que le pasamos
			name:    "Valid AuthService",
			cost:    bcrypt.MinCost,
			wantErr: nil,
			issuer:  &MockTokenIssuer{},
		},
		{
			name:    "Invalid AuthService",
			cost:    invalidCost,
			wantErr: bcrypt.InvalidCostError(invalidCost),
			issuer:  &MockTokenIssuer{},
		},
		{
			name:    "TokenIssuer nil",
			cost:    bcrypt.MinCost,
			wantErr: errNilTokenIssuer,
			issuer:  nil,
		},
	}

	for _, tt := range test {

		t.Run(tt.name, func(t *testing.T) {

			//PREPARACIONES
			//1. El repository
			repoMock := MockUserRepository{}

			//2. Creamos el servicio
			service, err := NewAuthService(&repoMock, tt.cost, tt.issuer)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error recibido = %v, se esperaba %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				if service != nil {
					t.Fatalf("se esperaba que el servicio fuera nil")
				}
				return
			}

			if service == nil {
				t.Fatalf("se esperaba que el servicio fuera diferente de nil")
			}

			//Comparamos si el hash que genero el constructor es correcto
			hashGenerado := []byte(service.referenceHash)
			passwordReference := []byte(passwordReferenceHash)

			err = bcrypt.CompareHashAndPassword(hashGenerado, passwordReference)
			if err != nil {
				t.Fatalf("error al comparar los hashes %v", err)
			}

			//Comprobacion del costo ocupado para generar el hash
			cost, err := bcrypt.Cost(hashGenerado)

			if err != nil {
				t.Fatalf("error al obtener el cost del hash de referencia: %v", err)
			}

			if cost != tt.cost {
				t.Fatalf("los hash de referencia se genero con costos diferentes, se uso: %d, y se esperaba: %d", cost, tt.cost)
			}
		})

	}
}
func TestAuthService_Register(t *testing.T) {

	var errDummy = errors.New("la base de datos no responde")
	test := []struct {
		name       string
		email      string
		password   string
		repoErr    error
		wantErr    error
		wantCalled bool
		wantEmail  string
	}{
		{
			name:       "Register a valid user",
			email:      "  Mario@Test.COM ",
			password:   "clave-segura-123",
			repoErr:    nil,
			wantErr:    nil,
			wantCalled: true,
			wantEmail:  "mario@test.com",
		},
		{
			name:       "Invalid password, too short",
			email:      "  Mario@Test.COM ",
			password:   "1234567",
			repoErr:    nil,
			wantErr:    domain.ErrPasswordTooShort,
			wantCalled: false,
			wantEmail:  "",
		},
		{
			name:       "Valid password: has exactly 8 characters",
			email:      "  Mario@Test.COM ",
			password:   "12345678",
			repoErr:    nil,
			wantErr:    nil,
			wantCalled: true,
			wantEmail:  "mario@test.com",
		},
		{
			name:       "Invalid password: rejected a password with 7 characters, although it occupies 14 bytes",
			email:      "  Mario@Test.COM ",
			password:   "ñññññññ",
			repoErr:    nil,
			wantErr:    domain.ErrPasswordTooShort,
			wantCalled: false,
			wantEmail:  "",
		},
		{
			name:       "Valid password: has exactly 72 bytes",
			email:      "  Mario@Test.COM ",
			password:   strings.Repeat("a", 72),
			repoErr:    nil,
			wantErr:    nil,
			wantCalled: true,
			wantEmail:  "mario@test.com",
		},
		{
			name:       "Invalid password: reject a password with 73 bytes",
			email:      "  Mario@Test.COM ",
			password:   strings.Repeat("a", 73),
			repoErr:    nil,
			wantErr:    domain.ErrPasswordTooLong,
			wantCalled: false,
			wantEmail:  "",
		},
		{
			name:       "Persistence error: duplicate email",
			email:      "  Mario@Test.COM ",
			password:   "clave-segura-123",
			repoErr:    domain.ErrEmailAlreadyExists,
			wantErr:    domain.ErrEmailAlreadyExists,
			wantCalled: true,
			wantEmail:  "mario@test.com",
		},
		{
			name:       "Error in database",
			email:      "  Mario@Test.COM ",
			password:   "clave-segura-123",
			repoErr:    errDummy,
			wantErr:    errDummy,
			wantCalled: true,
			wantEmail:  "mario@test.com",
		},
	}

	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockUserRepository{err: tt.repoErr}
			tokenMock := &MockTokenIssuer{}
			svc, err := NewAuthService(repo, bcrypt.MinCost, tokenMock)

			if err != nil {
				t.Fatalf("Error al cargar el servicio: %v", err)
			}

			user, err := svc.Register(context.Background(), tt.email, tt.password)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, se esperaba %v", err, tt.wantErr)
			}

			if repo.createCalled != tt.wantCalled {
				t.Fatalf("repositorio llamado = %v, se esperaba %v", repo.createCalled, tt.wantCalled)
			}
			if !tt.wantCalled {
				return
			}
			if repo.saved.Email != tt.wantEmail {
				t.Errorf("email guardado = %q, se esperaba %q", repo.saved.Email, tt.wantEmail)
			}

			if tt.wantErr != nil {
				return
			}

			if repo.saved.ID.Version() != 7 {
				t.Errorf("version del ID =%d, se esperaba 7", repo.saved.ID.Version())
			}

			if repo.saved.PasswordHash == tt.password {
				t.Error("se guardó la contraseña en texto plano")
			}
			if err := bcrypt.CompareHashAndPassword([]byte(repo.saved.PasswordHash), []byte(tt.password)); err != nil {
				t.Errorf("el hash no corresponde a la contraseña: %v", err)
			}
			if user.Email != tt.wantEmail {
				t.Errorf("email devuelto = %q, se esperaba %q", user.Email, tt.wantEmail)
			}
		})
	}
}

func TestAuthService_Login(t *testing.T) {

	accessToken := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJteS1hdXRoLXNlcnZlciIsInN1YiI6ImpvaG4iLCJhdWQiOiJteS1hcGkiLCJqdGkiOiIwMTliOGYzZS00YzJhLTdkMWUtOWEzYi01ZjZjN2Q4ZTlhMGIiLCJpYXQiOjE3NjQ4NjAwMDAsImV4cCI6NDEwMjQ0NDgwMH0.ZmlybWEtZmFsc2EtcGFyYS1wcnVlYmFzLTEyMzQ1Njc4OTA"
	expDateToken := time.Date(2026, time.December, 4, 20, 0, 0, 0, time.UTC)
	var errDummy = errors.New("la base de datos no responde")
	var errDummyToken = errors.New("error al emitir token")

	test := []struct {
		name              string
		email             string
		wantEmail         string
		passwordLogin     string
		storedPassword    string
		repoErr           error
		wantErr           error
		wantCalled        bool
		storedInvalidHash string
		wantCalledIssuer  bool
		wantToken         string
		wantExpiresAt     time.Time
		issuerErr         error
	}{
		{
			name:             "Valid login for User",
			email:            `Mariojose@Gmail.com`,
			wantEmail:        "mariojose@gmail.com",
			passwordLogin:    `clave-segura-123`,
			storedPassword:   `clave-segura-123`,
			repoErr:          nil,
			wantErr:          nil,
			wantCalled:       true,
			wantCalledIssuer: true,
			wantToken:        accessToken,
			wantExpiresAt:    expDateToken,
		},
		{
			name:             "User not found",
			email:            "Mariojose@Gmail.com",
			wantEmail:        "mariojose@gmail.com",
			passwordLogin:    "clave-segura-123",
			storedPassword:   `clave-segura-123`,
			repoErr:          domain.ErrUserNotFound,
			wantErr:          domain.ErrInvalidCredentials,
			wantCalled:       true,
			wantCalledIssuer: false,
			wantToken:        "",
			wantExpiresAt:    time.Time{},
		},
		{
			name:             "Invalid password",
			email:            "Mariojose@Gmail.com",
			wantEmail:        "mariojose@gmail.com",
			passwordLogin:    "clave-segura-123456",
			storedPassword:   `clave-segura-123`,
			repoErr:          nil,
			wantErr:          domain.ErrInvalidCredentials,
			wantCalled:       true,
			wantCalledIssuer: false,
			wantToken:        "",
			wantExpiresAt:    time.Time{},
		},
		{
			name:             "Repository failure",
			email:            "Mariojose@Gmail.com",
			wantEmail:        "mariojose@gmail.com",
			passwordLogin:    "clave-segura-123",
			storedPassword:   `clave-segura-123`,
			repoErr:          errDummy,
			wantErr:          errDummy,
			wantCalled:       true,
			wantCalledIssuer: false,
			wantToken:        "",
			wantExpiresAt:    time.Time{},
		},
		{
			name:             "Exactly 72 bytes",
			email:            "MARIOJOSE@Gmail.com",
			wantEmail:        "mariojose@gmail.com",
			passwordLogin:    strings.Repeat("a", 72),
			storedPassword:   strings.Repeat("a", 72),
			repoErr:          nil,
			wantErr:          nil,
			wantCalled:       true,
			wantCalledIssuer: true,
			wantToken:        accessToken,
			wantExpiresAt:    expDateToken,
		},
		{
			name:             "More than 72 bytes",
			email:            "MARIOJOSE@Gmail.com",
			passwordLogin:    strings.Repeat("a", 73),
			storedPassword:   strings.Repeat("a", 72),
			repoErr:          nil,
			wantErr:          domain.ErrInvalidCredentials,
			wantCalled:       false,
			wantCalledIssuer: false,
			wantToken:        "",
			wantExpiresAt:    time.Time{},
		},
		{
			name:              "Hash malformed",
			email:             "Mariojose@Gmail.com",
			wantEmail:         "mariojose@gmail.com",
			passwordLogin:     "clave-segura-123",
			storedPassword:    "short",
			repoErr:           nil,
			wantErr:           bcrypt.ErrHashTooShort,
			wantCalled:        true,
			storedInvalidHash: "hashInvalido",
			wantCalledIssuer:  false,
			wantToken:         "",
			wantExpiresAt:     time.Time{},
		},
		{
			name:             "Recognizes ErrUserNotFound even when wrapped.",
			email:            "Mariojose@Gmail.com",
			wantEmail:        "mariojose@gmail.com",
			passwordLogin:    "clave-segura-123",
			storedPassword:   `clave-segura-123`,
			repoErr:          fmt.Errorf("Error de dominio envuelto %w", domain.ErrUserNotFound),
			wantErr:          domain.ErrInvalidCredentials,
			wantCalled:       true,
			wantCalledIssuer: false,
			wantToken:        "",
			wantExpiresAt:    time.Time{},
		},
		{
			name:             "Using the reference hash",
			email:            "  Mariojose@Gmail.com",
			wantEmail:        "mariojose@gmail.com",
			passwordLogin:    passwordReferenceHash,
			repoErr:          domain.ErrUserNotFound,
			wantErr:          domain.ErrInvalidCredentials,
			wantCalled:       true,
			wantCalledIssuer: false,
			wantToken:        "",
			wantExpiresAt:    time.Time{},
		},
		{
			name:             "When issuing an access token",
			email:            "  Mariojose@Gmail.com",
			wantEmail:        "mariojose@gmail.com",
			passwordLogin:    "clave-segura-123",
			storedPassword:   `clave-segura-123`,
			repoErr:          nil,
			wantErr:          errDummyToken,
			wantCalled:       true,
			wantCalledIssuer: true,
			wantToken:        "",
			wantExpiresAt:    time.Time{},
			issuerErr:        errDummyToken,
		},
	}

	for _, tt := range test {

		t.Run(tt.name, func(t *testing.T) {

			//1. PREPARACIONES INICIALES

			//1.1 preparamos un hash valido con bcrypt para una contraseña conocida (la que ocuparemos en el caso feliz)

			var hash string
			if tt.storedInvalidHash == "" {
				passwordBytes := []byte(tt.storedPassword)
				hashBytes, err := bcrypt.GenerateFromPassword(passwordBytes, bcrypt.MinCost)
				if err != nil {
					t.Fatalf("error al generar una contraseña valida")
				}
				hashGenerated := string(hashBytes)
				hash = hashGenerated
			} else {
				hash = tt.storedInvalidHash
			}

			//1.2 preparamos el usuario que devolvera nuestro mock (Simula el resultado obtenido por findByEmail
			repo := &MockUserRepository{
				foundUser: domain.User{
					ID:           uuid.MustParse("019a15f2-8c34-7b21-9d45-6e8f0123abcd"),
					Email:        "mariojose@gmail.com",
					PasswordHash: hash,
					CreatedAt:    time.Date(2026, 10, 22, 9, 30, 0, 0, time.FixedZone("UTC-6", -6*60*60)),
				},
				err: tt.repoErr,
			}
			tokenMock := &MockTokenIssuer{
				issuerErr: tt.issuerErr, //error dependiendo del caso, dummy o nil
				token:     accessToken,  //valores fijos siempre
				expDate:   expDateToken, //valores fijos siempre
			}

			//2.Creamos el servicio y ejecutamos el metodo a probar, pasamos los argumentos necesarios
			service, err := NewAuthService(repo, bcrypt.MinCost, tokenMock)

			if err != nil {
				t.Fatalf("Error al cargar el servicio: %v", err)
			}

			authTokens, err := service.Login(context.Background(), tt.email, tt.passwordLogin)

			//Comprobamos, el error
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, se esperaba %v", err, tt.wantErr)
			}

			//Comprobamos que el servicio haya sido llamado
			if repo.findCalled != tt.wantCalled {
				t.Fatalf("repositorio llamado = %v, se esperaba %v", repo.findCalled, tt.wantCalled)
			}

			//Comprobamos que el email recibido por la búsqueda frente al esperado
			if repo.findEmail != tt.wantEmail {
				t.Fatalf("email recibido %q, se esperaba %q", repo.findEmail, tt.wantEmail)
			}

			//comprobaciones del token

			if tokenMock.called != tt.wantCalledIssuer {
				t.Fatalf("se obtuvo %v y se esperaba %v", tokenMock.called, tt.wantCalledIssuer)
			}
			if authTokens.AccessToken != tt.wantToken {
				t.Fatalf("se obtuvo %s y se esperaba %s", authTokens.AccessToken, tt.wantToken)
			}
			if !authTokens.ExpiresAt.Equal(tt.wantExpiresAt) {
				t.Fatalf("se obtuvo %s y se esperaba %s", authTokens.ExpiresAt, tt.wantExpiresAt)
			}

		})
	}

}
