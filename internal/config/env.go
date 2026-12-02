package config

type Env string

const (
	EnvProd Env = "prod"
	EnvTest Env = "test"
	EnvDev  Env = "dev"
)

func (e Env) IsValid() bool {
	switch e {
	case EnvProd, EnvTest, EnvDev:
		return true
	}
	return false
}
