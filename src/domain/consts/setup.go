package consts

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	Charset   = "qwertyuiopasdfghjklzxcvbnm1234567890!@#$%^&*()_+{}|:\"<>?,./;'[]\\-=~`'"
	HeaderPoW = "X-Proof-Of-Work"

	LimitElements  = 18
	LastingSession = time.Hour * 24 * 30
)

var (
	DirDB               = "./db/"
	DirRoot             = "./files"
	DirStatic           = "./static"
	Port                = "8080"
	DefaultPassword     = "1234"
	Signature           = "1234"
	JsRuntime           = ""
	ZerosLogin          = 4
	ZerosPasswordChange = 4
	ZerosForgotPassword = 5
	// Environment controls whether internal error details are returned to
	// clients. Default to production so a missing variable cannot leak debug
	// information.
	Environment = "production"
)

// ShowErrorDetails reports whether responses may include internal error text.
// Enable it only in local/development/test environments (APP_ENV).
func ShowErrorDetails() bool {
	switch Environment {
	case "development", "dev", "local", "test":
		return true
	default:
		return false
	}
}

func init() {
	_ = godotenv.Load(".env")
	_ = godotenv.Load(".env.local")
	environment := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	if environment == "" {
		environment = strings.ToLower(strings.TrimSpace(os.Getenv("ENV")))
	}
	if environment != "" {
		Environment = environment
	}
	dirDB := os.Getenv("DIR_DB")
	if dirDB != "" {
		DirDB = dirDB
	}
	dirRoot := os.Getenv("DIR_ROOT")
	if dirRoot != "" {
		DirRoot = dirRoot
	}

	defaultPassword := os.Getenv("DEFAULT_PASSWORD")
	if defaultPassword != "" {
		DefaultPassword = defaultPassword
	}
	port := os.Getenv("PORT")
	if port != "" {
		Port = port
	}
	signature := os.Getenv("SIGNATURE")
	if signature != "" {
		Signature = signature
	}
	jsRuntime := os.Getenv("JS_RUNTIME")
	if jsRuntime != "" {
		JsRuntime = jsRuntime
	}
	dirStatic := os.Getenv("DIR_STATIC")
	if dirStatic != "" {
		DirStatic = dirStatic
	}
	zerosLogin, err := strconv.Atoi(os.Getenv("ZEROS_LOGIN"))
	if err == nil {
		ZerosLogin = zerosLogin
	}
	zerosPasswordChange, err := strconv.Atoi(os.Getenv("ZEROS_PASSWORD_CHANGE"))
	if err == nil {
		ZerosPasswordChange = zerosPasswordChange
	}
	zerosForgotPassword, err := strconv.Atoi(os.Getenv("ZEROS_FORGOT_PASSWORD"))
	if err == nil {
		ZerosForgotPassword = zerosForgotPassword
	}
}
