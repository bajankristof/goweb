package config

type AuthConfig struct {
	SessionIdleTimeout Duration `toml:"session_idle_timeout" env:"-"`
	SessionMaxAge      Duration `toml:"session_max_age" env:"-"`
}
