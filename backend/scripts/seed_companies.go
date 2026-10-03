// Package scripts holds one-off commands run from cmd/main.go.
package scripts

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"log"
	"os"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/storage"
)

// minSeedColumns: name, careers_url, ats, board_token (company_type is optional).
const minSeedColumns = 4

// SeedCompanies loads companies from a CSV file (name,careers_url,ats,board_token,company_type).
// Companies already listed (same ATS and board) are skipped, so it is safe to run again.
func SeedCompanies(args []string) {
	c, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Could not load config: %v", err)
	}
	logger.InitLogger()
	lg := logger.GetLogger()

	file := c.Crawl.SeedFile
	if len(args) > 0 {
		file = args[0]
	}

	f, err := os.Open(file) //nolint:gosec // path from config or the operator's own argument
	if err != nil {
		lg.Errorf("Could not open seed file %s: %v", file, err)
		return
	}
	defer func() { _ = f.Close() }()

	db := storage.ConnectPostgresDB(c.DB)
	defer storage.CloseDB()

	infraServices, err := internal.NewInfraServices(c, db)
	if err != nil {
		lg.Errorf("Could not set up services: %v", err)
		return
	}

	services := internal.NewServices(repository.NewRepository(db), infraServices)
	ctx := context.Background()

	reader := csv.NewReader(f)
	added, skipped, line := 0, 0, 0

	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		line++

		if err != nil {
			lg.Errorf("Line %d: %v", line, err)
			return
		}

		if line == 1 || len(record) < minSeedColumns {
			continue
		}

		ats := atsenum.ATS(strings.ToUpper(strings.TrimSpace(record[2])))
		companyType := ""
		if len(record) > minSeedColumns {
			companyType = strings.ToUpper(strings.TrimSpace(record[minSeedColumns]))
		}

		created, appErr := services.CompanyService.SeedCompany(ctx, strings.TrimSpace(record[0]), strings.TrimSpace(record[1]),
			ats, strings.TrimSpace(record[3]), companyType)
		if appErr != nil {
			lg.Errorf("Line %d (%s): %s", line, record[0], appErr.Message)
			return
		}

		if created {
			added++
		} else {
			skipped++
		}
	}

	lg.Infof("Seed done: %d companies added, %d already listed", added, skipped)
}
