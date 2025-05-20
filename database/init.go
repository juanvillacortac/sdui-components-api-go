package database

import (
	dbpq "bitbucket.org/bakingthecookie/sdui-core-go/pkg/db/postgres"
	"github.com/jmoiron/sqlx"
	"go.mnc.gt/log"
)

var db *sqlx.DB

func init() {
	log.Debug("Connecting to Postgres database...")
	dbInstance, err := dbpq.ConnectToNewSQLInstance(dbpq.DefaultConnectionString)
	if err != nil {
		log.Panic(err)
	}
	db = dbpq.GetSQLXInstance(dbInstance)
}
