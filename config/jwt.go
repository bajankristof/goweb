package config

type JWTConfig struct {
	SigningKey ECDSAPrivateKey `toml:"signing_key" env:"JWT_SIGNING_KEY"`
}
