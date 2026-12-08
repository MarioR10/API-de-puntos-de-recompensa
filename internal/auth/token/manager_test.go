package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestManager_IssueAccessToken(t *testing.T) {

	//Datos de prueba necesarios

	secret := []byte("estodebeparecerunallaverealperonoloesrealmentetomaloencuenta")
	TTL := 15 * time.Minute
	issuer := "api-prueba"
	subject := uuid.New()

	test := []struct {
		name    string
		secret  []byte
		TTL     time.Duration
		issuer  string
		subject uuid.UUID
	}{
		{
			name:    "Valid issuance",
			secret:  secret,
			TTL:     TTL,
			issuer:  issuer,
			subject: subject,
		},
	}
	for _, tt := range test {

		t.Run(tt.name, func(t *testing.T) {

			var claims jwt.RegisteredClaims

			//Creamos el servicio emisor de tokens
			manager := NewManager(tt.secret, tt.TTL, tt.issuer)

			//Llamamos al metodo a probar
			tokenString, expDate, err := manager.IssueAccessToken(tt.subject)
			if err != nil {
				t.Fatalf("ocurrio un error, se obtuvo: %v", err)
			}

			//parsemoas el token obtenido para valdiar sus valores

			//Recibe un JWT que llego como texto, revisa que sea autentico y que no haya vencido, si es valido nos devuelve el contenido (payload)
			//Cuando creamos uno lo armamos y firmamos NewWithClaims + SignedString, aca leemos uno existente
			_, err = jwt.ParseWithClaims(
				tokenString, // JWT completo como texto (header.payload.firma)
				&claims,     //claims un contenedor vacio con los claims estandar, la funcion lo llena
				func(token *jwt.Token) (any, error) { return tt.secret, nil }, //devuelve el secret y nil (o un error)
				jwt.WithValidMethods([]string{"HS256"}),                       //unico algoritmo de firma que aceptamos
			)
			if err != nil {
				t.Fatalf("ocurrio un error, se obtuvo: %v", err)
			}

			//comparamos con los valores ya registrados en el struct vacio

			if claims.Subject != tt.subject.String() {
				t.Errorf("subject = %s, want %s", claims.Subject, tt.subject)
			}
			if claims.Issuer != tt.issuer {
				t.Errorf("issuer = %s, want %s", claims.Issuer, tt.issuer)
			}
			if claims.ID == "" {
				t.Errorf("jti = %s, se esperaba diferente de vacio", claims.ID)
			}

			// Validamos cuánto dura el token (exp - iat).
			// ExpiresAt e IssuedAt son punteros a l tipo NumericDate (*jwt.NumericDate); con .Time accedemos al campo Time del struct y este  almacena fechas.
			// guarda la fecha real (time.Time) para poder operar con ella.
			exp := claims.ExpiresAt.Time // momento en que vence el token
			iat := claims.IssuedAt.Time  // momento en que se emitió el token

			// Sub (metodo de time.Time) resta las dos fechas y devuelve un time.Duration.
			duration := exp.Sub(iat) // exp - iat

			if duration != tt.TTL {
				t.Errorf("TTL = %s, want %s", duration, tt.TTL)
			}

			//descarta todo lo que sea mas pequeño que esa unidad que le pasamos, aqui descarta los nano segundos
			//ExpiresAt = 2026-12-07 16:18:13 -0600 CST, want 2026-12-07 22:18:13.8544715 +0000 UTC
			//con equals no importa la zona horaria y con truncate le quitamos los nanos segundos que no tiene la primera, asi la comparacion no falla
			if !claims.ExpiresAt.Equal(expDate.Truncate(time.Second)) {
				t.Errorf("ExpiresAt = %s, want %s", claims.ExpiresAt.Time, expDate.Truncate(time.Second))
			}

		})
	}

}
