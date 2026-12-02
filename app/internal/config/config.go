package config

import (
	"time"

	"github.com/spf13/viper"
)

type AppConfig struct {
	Name    string
	Env     string
	Version string
}

type HTTPConfig struct {
	Host         string
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type ThirdPartyService struct {
	Url string
}

type SQLConfig struct {
	Host              string
	Port              string
	DBName            string
	User              string
	Password          string
	Timeout           time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	InterpolateParams bool
	Charset           string
	ParseTime         bool
	Timezone          string
	Collation         string
	ConnMaxLifetime   time.Duration
	MaxOpenConns      int
	MaxIdleConns      int
}

type JWTConfig struct {
	Secret      string
	ExpireHours int
}

type PasswordConfig struct {
	BcryptCost int
}

type RateLimitConfig struct {
	MaxAttempts    int
	WindowMinutes  int
	LockoutMinutes int
}

type CORSConfig struct {
	AllowedOrigins string
}

type CookieConfig struct {
	Domain   string
	Secure   bool
	SameSite string
}

type Config struct {
	App AppConfig

	// Server
	HTTP HTTPConfig

	MainDB SQLConfig

	Service1 ThirdPartyService

	// Authentication
	JWT       JWTConfig
	Password  PasswordConfig
	RateLimit RateLimitConfig
	CORS      CORSConfig
	Cookie    CookieConfig
}

func NewConfig(filePath string) (Config, error) {
	viper.SetConfigFile(filePath)

	conf := Config{}
	if err := viper.ReadInConfig(); err != nil {
		return conf, err
	}

	viper.SetDefault("app.name", "testapp")
	viper.SetDefault("app.env", "dev")
	viper.SetDefault("app.version", "v1")
	viper.SetDefault("http.read_timeout", "1s")
	viper.SetDefault("http.write_timeout", "1s")
	viper.SetDefault("jwt.expire_hours", 168)
	viper.SetDefault("password.bcrypt_cost", 12)
	viper.SetDefault("rate_limit.max_attempts", 5)
	viper.SetDefault("rate_limit.window_minutes", 15)
	viper.SetDefault("rate_limit.lockout_minutes", 30)
	viper.SetDefault("cors.allowed_origins", "http://localhost:3000")
	viper.SetDefault("cookie.domain", ".localhost")
	viper.SetDefault("cookie.secure", false)
	viper.SetDefault("cookie.same_site", "lax")

	conf = Config{
		App: AppConfig{
			Name:    viper.GetString("app.name"),
			Env:     viper.GetString("app.env"),
			Version: viper.GetString("app.version"),
		},

		HTTP: HTTPConfig{
			Host:         viper.GetString("http.host"),
			Port:         viper.GetString("http.port"),
			ReadTimeout:  viper.GetDuration("http.read_timeout"),
			WriteTimeout: viper.GetDuration("http.write_timeout"),
		},

		MainDB: SQLConfig{
			Host:              viper.GetString("main_db.host"),
			Port:              viper.GetString("main_db.port"),
			DBName:            viper.GetString("main_db.name"),
			User:              viper.GetString("main_db.user"),
			Password:          viper.GetString("main_db.password"),
			ReadTimeout:       viper.GetDuration("main_db.read_timeout"),
			WriteTimeout:      viper.GetDuration("main_db.write_timeout"),
			Timeout:           viper.GetDuration("main_db.timeout"),
			InterpolateParams: false,
			Charset:           "UTF-8",
			ParseTime:         true,
			Timezone:          "Europe/Moscow",
			Collation:         "",
		},

		JWT: JWTConfig{
			Secret:      viper.GetString("jwt.secret"),
			ExpireHours: viper.GetInt("jwt.expire_hours"),
		},

		Password: PasswordConfig{
			BcryptCost: viper.GetInt("password.bcrypt_cost"),
		},

		RateLimit: RateLimitConfig{
			MaxAttempts:    viper.GetInt("rate_limit.max_attempts"),
			WindowMinutes:  viper.GetInt("rate_limit.window_minutes"),
			LockoutMinutes: viper.GetInt("rate_limit.lockout_minutes"),
		},

		CORS: CORSConfig{
			AllowedOrigins: viper.GetString("cors.allowed_origins"),
		},

		Cookie: CookieConfig{
			Domain:   viper.GetString("cookie.domain"),
			Secure:   viper.GetBool("cookie.secure"),
			SameSite: viper.GetString("cookie.same_site"),
		},
	}

	return conf, nil
}
