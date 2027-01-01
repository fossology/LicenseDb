// SPDX-FileCopyrightText: © Fossology contributors
//
// SPDX-License-Identifier: GPL-2.0-only

package test

import (
	"net/http"
	"testing"

	"github.com/fossology/LicenseDb/pkg/db"
	"github.com/stretchr/testify/require"
)

func TestEmptyExportsReturnArrays(t *testing.T) {
	loginAs(t, "admin")

	// Shadow the seeded tables with empty temporary tables on the transaction's
	// connection. Other tests retain their original data after rollback.
	originalDB := db.DB
	tx := originalDB.Begin()
	require.NoError(t, tx.Error)
	db.DB = tx
	t.Cleanup(func() {
		db.DB = originalDB
		tx.Rollback()
	})

	require.NoError(t, tx.Exec("CREATE TEMP TABLE license_dbs (LIKE public.license_dbs) ON COMMIT DROP").Error)
	require.NoError(t, tx.Exec("CREATE TEMP TABLE obligations (LIKE public.obligations) ON COMMIT DROP").Error)

	for _, path := range []string{"/licenses/export", "/obligations/export"} {
		t.Run(path, func(t *testing.T) {
			w := makeRequest("GET", path, nil, true)
			require.Equal(t, http.StatusOK, w.Code)
			require.Contains(t, w.Header().Get("Content-Type"), "application/json")
			require.Contains(t, w.Header().Get("Content-Disposition"), "attachment;")
			require.JSONEq(t, "[]", w.Body.String())
		})
	}
}
