// SPDX-License-Identifier: GPL-2.0-only
package api

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fossology/LicenseDb/pkg/db"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestEmptyPreviewsReturnArrays(t *testing.T) {
	connection, err := sql.Open("postgres", "")
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	database, err := gorm.Open(postgres.New(postgres.Config{Conn: connection}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Callback().Query().Replace("gorm:query", func(tx *gorm.DB) { tx.RowsAffected = 0 }); err != nil {
		t.Fatal(err)
	}
	previous := db.DB
	db.DB = database
	defer func() { db.DB = previous }()

	router := gin.New()
	router.GET("/licenses", GetAllLicensePreviews)
	router.GET("/obligations", GetAllObligationPreviews)
	for _, test := range []struct{ path, expected string }{
		{"/licenses", `"licenses":[]`},
		{"/obligations", `"data":[]`},
	} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), test.expected) {
			t.Errorf("%s: unexpected response %d: %s", test.path, response.Code, response.Body.String())
		}
	}
}
