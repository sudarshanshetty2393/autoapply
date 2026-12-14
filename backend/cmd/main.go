package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/joho/godotenv"

	"github.com/sudarshanshetty2393/autoapply/backend/docs"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/appserver"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/worker"
	"github.com/sudarshanshetty2393/autoapply/backend/migrations"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/crypto"
	"github.com/sudarshanshetty2393/autoapply/backend/scripts"
)

// @title JobStride API
// @version 1.0
// @description Backend API for JobStride: profile, resumes, search profiles, matched jobs, queue and history.
// @BasePath /
// @securityDefinitions.apikey ExtensionToken
// @in header
// @name Authorization
// @description "Bearer <extension token>" from POST /api/v1/extension/tokens
func main() {
	flag.Parse()

	args := flag.Args()
	if err := godotenv.Load(); err != nil {
		fmt.Println("no .env file loaded, using environment variables: " + err.Error())
	}
	if len(args) < 1 {
		fmt.Println("Please specify a command: appserver | worker | migrate | rollback [id] | " +
			"seed companies|salary-bands [file] | crypto genkey | backup save|fetch|fail")
		os.Exit(1)
	}

	switch args[0] {
	case "appserver":
		fmt.Println("Running migrations...")
		migrations.Migrate()
		fmt.Println("Starting appserver...")
		docs.SwaggerInfo.Host = os.Getenv("SWAGGER_HOST")
		appserver.StartServer()
	case "worker":
		fmt.Println("Starting worker...")
		worker.StartWorker()
	case "migrate":
		fmt.Println("Running migrations...")
		migrations.Migrate()
	case "rollback":
		fmt.Println("Removing last migrations...")
		migrations.Rollback(args[1:])
	case "seed":
		switch {
		case len(args) >= 2 && args[1] == "companies":
			scripts.SeedCompanies(args[2:])
		case len(args) >= 2 && args[1] == "salary-bands":
			scripts.SeedSalaryBands(args[2:])
		default:
			fmt.Println("usage: seed companies [file.csv] | seed salary-bands [file.csv]")
			os.Exit(1)
		}
	case "crypto":
		runCrypto(args[1:])
	case "backup":
		scripts.Backup(args[1:])
	default:
		fmt.Printf("Unknown command: %s\n", args[0])
		os.Exit(1)
	}
}

// runCrypto handles "crypto genkey": prints a new AES-256 key for CRYPTO_KEYS.
func runCrypto(args []string) {
	if len(args) < 1 || args[0] != "genkey" {
		fmt.Println("usage: crypto genkey")
		os.Exit(1)
	}

	key, err := crypto.GenerateKey()
	if err != nil {
		fmt.Println("generating key failed: " + err.Error())
		os.Exit(1)
	}

	fmt.Println(key)
}
