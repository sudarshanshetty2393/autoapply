package scripts

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/storage"
)

const (
	bandColumns = 4
	bandSource  = "ESTIMATE"
)

// SeedSalaryBands loads estimated CTC bands (company,level,min_lpa,max_lpa) for companies
// already in the directory. Existing shared bands are updated; users' own bands are untouched.
func SeedSalaryBands(args []string) {
	c, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Could not load config: %v", err)
	}
	logger.InitLogger()
	lg := logger.GetLogger()

	file := c.Match.SalaryBandsFile
	if len(args) > 0 {
		file = args[0]
	}

	f, err := os.Open(file) //nolint:gosec // path from config or the operator's own argument
	if err != nil {
		lg.Errorf("Could not open %s: %v", file, err)
		return
	}
	defer func() { _ = f.Close() }()

	db := storage.ConnectPostgresDB(c.DB)
	defer storage.CloseDB()

	repo := repository.NewRepository(db)
	ctx := context.Background()

	companies, _, appErr := repo.CompanyRepository.List(ctx, repository.CompanyFilter{Limit: math.MaxInt32}, nil)
	if appErr != nil {
		lg.Errorf("Could not load companies: %s", appErr.Message)
		return
	}

	byName := map[string]string{}
	for _, co := range companies {
		byName[strings.ToLower(co.Name)] = co.ID
	}

	reader := csv.NewReader(f)
	saved, unknown, line := 0, 0, 0

	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		line++

		if err != nil || len(record) < bandColumns {
			lg.Errorf("Line %d is not company,level,min_lpa,max_lpa", line)
			return
		}
		if line == 1 {
			continue
		}

		companyId, ok := byName[strings.ToLower(strings.TrimSpace(record[0]))]
		if !ok {
			unknown++
			continue
		}

		minLpa, errMin := strconv.ParseFloat(strings.TrimSpace(record[2]), 64)
		maxLpa, errMax := strconv.ParseFloat(strings.TrimSpace(record[3]), 64)
		if errMin != nil || errMax != nil || minLpa > maxLpa {
			lg.Errorf("Line %d has an invalid range", line)
			return
		}

		band := entity.SalaryBand{
			CompanyId: companyId, Level: strings.ToUpper(strings.TrimSpace(record[1])),
			MinLpa: minLpa, MaxLpa: maxLpa, Source: bandSource,
		}
		band.ID = entity.NewID()

		if appErr := repo.SalaryBandRepository.Upsert(ctx, band, nil); appErr != nil {
			lg.Errorf("Line %d: %s", line, appErr.Message)
			return
		}
		saved++
	}

	lg.Infof("Salary bands: %d saved, %d skipped (company not in the directory)", saved, unknown)
}
