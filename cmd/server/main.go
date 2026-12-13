// Command server runs the app as a plain HTTP server, or as an AWS Lambda when started by the Lambda runtime.
package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	"github.com/joho/godotenv"

	"github.com/alectronic0/steam-app/internal/api"
	"github.com/alectronic0/steam-app/internal/cache"
	"github.com/alectronic0/steam-app/internal/steam"
	"github.com/alectronic0/steam-app/web"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	_ = godotenv.Load() // optional: .env only for local dev

	key := os.Getenv("STEAM_API_KEY")
	if key == "" {
		return errors.New("STEAM_API_KEY not set")
	}
	c, err := cache.New(os.Getenv("REDIS_URL"))
	if err != nil {
		return err
	}
	handler := api.New(steam.New(key), c, web.Dist())

	if os.Getenv("AWS_LAMBDA_RUNTIME_API") != "" {
		lambda.Start(httpadapter.NewV2(handler).ProxyWithContext)
		return nil
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      60 * time.Second,
	}
	log.Printf("listening on %s", srv.Addr)
	return srv.ListenAndServe()
}
