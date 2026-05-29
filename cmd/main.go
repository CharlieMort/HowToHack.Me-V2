package main

import (
	"fmt"
	"net/http"

	"example.com/cmd/api"
	"example.com/cmd/database"
	"example.com/cmd/tools"
	"example.com/cmd/web"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	tools.CheckNilError(err, "Failed To Load Dot Env")
	mux := http.NewServeMux()
	database.DatabaseInit()
	defer database.CloseDatabase()

	api.APIHandlers(mux)
	web.FrontendHandlers(mux)

	fmt.Println("Listening on :3000")
	err = http.ListenAndServe(":3000", mux)
	tools.CheckNilError(err, "Failed to start http server")
}
