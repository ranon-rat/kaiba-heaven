package consts

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

const (
	LimitElements  = 18
	LastingSession = time.Hour * 24 * 30
)

var (
	DirDB           = "./db/"
	DirRoot         = "./files"
	DirStatic       = "./static"
	Port            = "8080"
	DefaultPassword = "1234"
	Signature       = "1234"
	JsRuntime       = ""
)

func init() {
	godotenv.Load(".env", ".env.local")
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
}
