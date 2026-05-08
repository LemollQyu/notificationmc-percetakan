package config

type Config struct {
	App      AppConfig      `yaml:"app" validate:"required"`
	Database DatabaseConfig `yaml:"database" validate:"required"`
	Secret   SecretConfig   `yaml:"secret" validate:"required"`
	Email    EmailSecret    `yaml:"email" validate:"required"`
}

type AppConfig struct {
	Port string `yaml:"port" validate:"required"`
	Url  string `yaml:"url" validate:"required"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host" validate:"required"`
	User     string `yaml:"user" validate:"required"`
	Password string `yaml:"password" validate:"required"`
	Name     string `yaml:"name" validate:"required"`
	Port     string `yaml:"port" validate:"required"`
}

type SecretConfig struct {
	JWTSecret string `yaml:"jwt_secret" validate:"required"`
}

type EmailSecret struct {
	SmtpHost    string `yaml:"smtp_host" validate:"required"`
	SmtpPort    string `yaml:"smtp_port" validate:"required"`
	EmailHost   string `yaml:"email_host" validate:"required"`
	EmailSecret string `yaml:"email_secret" validate:"required"`
}
