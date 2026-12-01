package database

import (
	"strings"
	"testing"
)

func TestConfigDSN_ValidateDatabaseParameters(t *testing.T) {

	test := []struct {
		name       string
		dsn        ConfigDSN
		wantErr    bool
		wantFields []string
	}{
		{
			name: "valid parameters",
			dsn: ConfigDSN{
				Host:     "localhost",
				Port:     5432,
				User:     "prueba",
				Password: "prueba",
				DBName:   "prueba base de datos",
				SSLMode:  "disable",
			},
			wantErr:    false,
			wantFields: []string{},
		},
		{
			name: "empty host",
			dsn: ConfigDSN{
				Host:     "",
				Port:     5432,
				User:     "prueba",
				Password: "prueba",
				DBName:   "prueba base de datos",
				SSLMode:  "disable",
			},
			wantErr:    true,
			wantFields: []string{"host"},
		},
		{
			name: "host only with spaces",
			dsn: ConfigDSN{
				Host:     "    ",
				Port:     5432,
				User:     "prueba",
				Password: "prueba",
				DBName:   "prueba base de datos",
				SSLMode:  "disable",
			},
			wantErr:    true,
			wantFields: []string{"host"},
		},
		{
			name: "Invalid port equal to zero",
			dsn: ConfigDSN{
				Host:     "localhost",
				Port:     0,
				User:     "prueba",
				Password: "prueba",
				DBName:   "prueba base de datos",
				SSLMode:  "disable",
			},
			wantErr:    true,
			wantFields: []string{"port"},
		},
		{
			name: "Invalid port equal to 70000",
			dsn: ConfigDSN{
				Host:     "localhost",
				Port:     70000,
				User:     "prueba",
				Password: "prueba",
				DBName:   "prueba base de datos",
				SSLMode:  "disable",
			},
			wantErr:    true,
			wantFields: []string{"port"},
		},
		{
			name: "valid password",
			dsn: ConfigDSN{
				Host:     "localhost",
				Port:     5432,
				User:     "prueba",
				Password: "prueba   ",
				DBName:   "prueba base de datos",
				SSLMode:  "disable",
			},
			wantErr:    false,
			wantFields: []string{},
		},
		{
			name: "empty host and invalid port",
			dsn: ConfigDSN{
				Host:     "",
				Port:     70000,
				User:     "prueba",
				Password: "prueba",
				DBName:   "prueba base de datos",
				SSLMode:  "disable",
			},
			wantErr:    true,
			wantFields: []string{"port", "host"},
		},
	}
	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {

			//Validaciones
			err := tt.dsn.ValidateDatabaseParameters()

			huboError := err != nil
			if tt.wantErr != huboError {
				t.Fatalf("obtuvimos %t, y se esperaba %t", huboError, tt.wantErr)
			}

			if err != nil {

				for _, parametro := range tt.wantFields {

					if strings.Contains(err.Error(), parametro) != true {
						t.Fatalf(" Se esperaba %s", parametro)
					}
				}

			}

		})
	}
}

func TestMapperDSN(t *testing.T) {

	password := []string{"p@ss", "w:rd/#?%&'"}

	tests := []struct {
		name    string
		configs ConfigDSN
		wantErr bool
	}{
		{
			name: "Successful mapping",
			configs: ConfigDSN{
				Host:     "localhost",
				Port:     5432,
				User:     "postgres",
				Password: "postgres",
				DBName:   "mi base",
				SSLMode:  "disable",
			},
			wantErr: false,
		},
		{
			name: "Successful mapping- parameters with spaces and special caracters",
			configs: ConfigDSN{
				Host:     "localhost",
				Port:     5432,
				User:     "mario admin",
				Password: "p@ss w:rd/#?%&'",
				DBName:   "mi base",
				SSLMode:  "require",
			},
			wantErr: false,
		},
		{

			name: "Unsuccessful mapping",
			configs: ConfigDSN{
				Host:     "localhost",
				Port:     5432,
				User:     "mario admin",
				Password: "p@ss w:rd/#?%&'",
				DBName:   "mi base",
				SSLMode:  "invalid",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			//Llamamos a la funcion mapeadora
			dsn, err := MapperDSN(tt.configs)

			huboError := err != nil
			if tt.wantErr != huboError {
				t.Fatalf("obtuvimos %t, y se esperaba %t", huboError, tt.wantErr)
			}

			if huboError {
				if dsn != nil {
					t.Fatalf("se esperaba que fuera nil")

				}

				for _, parametro := range password {

					if strings.Contains(err.Error(), parametro) == true {
						t.Fatal(" No se esperaba el texto en el resultado final")
					}
				}

				return
			}

			if dsn.ConnConfig.Database != tt.configs.DBName {
				t.Errorf("se obtuvo %s, y se esperaba %s", dsn.ConnConfig.Database, tt.configs.DBName)
			}
			if dsn.ConnConfig.Password != tt.configs.Password {
				t.Error("la contraseña no coincide con lo esperado")
			}
			if dsn.ConnConfig.User != tt.configs.User {
				t.Errorf("se obtuvo %s, y se esperaba %s", dsn.ConnConfig.User, tt.configs.User)
			}

		})
	}
}
