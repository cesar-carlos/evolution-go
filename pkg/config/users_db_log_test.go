package config

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestUsersDBErrorLogOmitsInstanceToken(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var output bytes.Buffer
	orm, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{Logger: usersDBLogger(log.New(&output, "", 0))})
	if err != nil {
		t.Fatal(err)
	}
	const token = "fake-private"
	mock.ExpectQuery("SELECT").WithArgs(token, 1).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	var row struct{ ID string }
	if err := orm.Table("instances").Where("token = ?", token).Take(&row).Error; err != gorm.ErrRecordNotFound {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), token) || !strings.Contains(output.String(), "SELECT") {
		t.Fatal("SQL diagnostics lost or credentials exposed")
	}
}
