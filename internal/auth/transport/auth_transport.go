package transport

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/MarioR10/Proyecto-Go/internal/auth/domain"
	"github.com/google/uuid"
)

//capa que traduce HTTP a negocio

type AuthHandler struct {
	authService authService
	logger      *slog.Logger
}

const tokenType = "Bearer"

func NewAuthHandler(authService authService, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{authService: authService, logger: logger}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	//request
	var request loginRequest

	//1. validamos el JSON body que viene la request
	err := decodeJSONBody(w, r, &request)

	//1.1 Validamos que el error que devuelve sea del tipo que manejamos en la funcion helper
	//    si es asi, copiamos el contenido en dicha variable, para poder manejar sus datos, mensaje y status
	if err != nil {
		var mr *malformedRequest
		if errors.As(err, &mr) {
			writeProblem(w, mr.status, mr.message)
			return
		}
		h.logger.ErrorContext(r.Context(), "Ocurrio un error al decodificar el body del request ", "error", err.Error())
		writeProblem(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
		return
	}

	//2. Validamos que los campos que vienen en la request no sean vacios //preguntar si es correcto
	if strings.TrimSpace(request.Password) == "" {
		msg := "the password is required to log in"
		writeProblem(w, http.StatusBadRequest, msg)
		return
	}
	if strings.TrimSpace(request.Email) == "" {
		msg := "the email is required to log in"
		writeProblem(w, http.StatusBadRequest, msg)
		return
	}

	//3. Llamamos al servicio
	authToken, err := h.authService.Login(r.Context(), request.Email, request.Password)
	if err != nil {
		h.writeServiceError(r.Context(), w, err)
		return
	}

	// Convertimos el resultado del service al DTO de respuesta HTTP
	responseDTO := loginResponse{
		AccessToken: authToken.AccessToken,
		TokenType:   tokenType,
		// expires_in debe ir en segundos restantes (RFC 6749, sección 5.1),
		// pero el service devuelve una fecha (ExpiresAt, time.Time).
		// No usamos time.Duration en el DTO porque JSON lo serializaría
		// en nanosegundos (900000000000 en vez de 900).
		// time.Until calcula lo que falta, desde el instante en que se llama hasta esa fecha;
		//devuelve un Duration en nanosegundos el .Seconds()lo pasa a segundoscomo  float64
		// y int() trunca/descarta los decimales.
		ExpiresIn: int(time.Until(authToken.ExpiresAt).Seconds()),
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, responseDTO)
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {

	//Request
	var request registerRequest

	//1. Validamos el JSON body que viene el la request
	err := decodeJSONBody(w, r, &request)

	//1.1 Validamos que el error que devuelve sea del tipo que manejamos en la funcion helper
	//    si es asi, copiamos el contenido en dicha variable, para poder manejar sus datos, mensaje y status
	if err != nil {
		var mr *malformedRequest
		if errors.As(err, &mr) {
			writeProblem(w, mr.status, mr.message)
			return
		}
		h.logger.ErrorContext(r.Context(), "Ocurrio un error al decodificar el body del request ", "error", err.Error())
		writeProblem(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
		return
	}

	//2. Validamos que los campos que vienen en la request no sean vacios
	if strings.TrimSpace(request.Password) == "" {
		msg := "when registering, the password field is required"

		writeProblem(w, http.StatusBadRequest, msg)
		return
	}
	if strings.TrimSpace(request.Email) == "" {
		msg := "when registering, the email field is required"
		writeProblem(w, http.StatusBadRequest, msg)
		return
	}

	//3. Llamamos al servicio
	user, err := h.authService.Register(r.Context(), request.Email, request.Password)

	if err != nil {
		h.writeServiceError(r.Context(), w, err)
		return
	}
	//4. Convertimos dominio a dto de respuesta
	responseDTO := registerResponse{
		ID:        user.ID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.UTC(),
	}

	//enviamos la respuesta
	writeJSON(w, http.StatusCreated, responseDTO)
}

// funcion que nos ayuda a estandarizar lo que mandamos cuando es un error generico
func (h *AuthHandler) writeGeneralError(ctx context.Context, w http.ResponseWriter, err error) {
	h.logger.ErrorContext(ctx, "Ocurrio un error en la llamada al servicio ", "error", err.Error())
	msg := "An unexpected error occurred on our end. Please try again"
	writeProblem(w, http.StatusInternalServerError, msg)
}

// funcion que nos permite traducir decisiones del servicio (errores) a HTTP
func (h *AuthHandler) writeServiceError(ctx context.Context, w http.ResponseWriter, err error) {

	//Seleccionamos a que caso pertenece el error
	switch {
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		msg := "The email address is already in use. Please try another one"
		writeProblem(w, http.StatusConflict, msg)
		return
	case errors.Is(err, domain.ErrPasswordTooLong):
		msg := "The password exceeds the maximum allowed length"
		writeProblem(w, http.StatusBadRequest, msg)
		return
	case errors.Is(err, domain.ErrPasswordTooShort):
		msg := "The password is shorter than the minimum required length"
		writeProblem(w, http.StatusBadRequest, msg)
		return
	case errors.Is(err, domain.ErrInvalidCredentials):
		msg := "Bad credentials"
		writeProblem(w, http.StatusBadRequest, msg)
	default:
		h.writeGeneralError(ctx, w, err)
		return
	}
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registerResponse struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}
