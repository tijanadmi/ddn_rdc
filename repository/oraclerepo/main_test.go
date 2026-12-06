package oraclerepo

import (
	"context"
	"database/sql"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/sijms/go-ora/v2"
	"github.com/tijanadmi/ddn_rdc/repository"
	"github.com/tijanadmi/ddn_rdc/util"
)

// var testDB *sql.DB

var testRepo repository.DatabaseRepo

func TestMain(m *testing.M) {
	if os.Getenv("TIS_ORACLE_TEST") != "1" {
		os.Exit(m.Run())
	}
	if strings.TrimSpace(os.Getenv(oracleTestUsernameEnv)) == "" {
		log.Fatalf("%s is required when TIS_ORACLE_TEST=1", oracleTestUsernameEnv)
	}
	config, err := util.LoadConfig("../..")
	if err != nil {
		log.Fatal("cannot load Oracle test configuration")
	}

	testDB, err := sql.Open(config.DBDriver, config.DBSource)
	if err != nil {
		log.Fatal("cannot initialize Oracle test connection")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = testDB.PingContext(ctx)
	if err != nil {
		log.Fatal("cannot initialize Oracle test connection")
	}

	testRepo = &OracleDBRepo{DB: testDB}

	// run tests
	code := m.Run()

	os.Exit(code)

}
