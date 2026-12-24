// SPDX-FileCopyrightText: 2026 Utkarsh Sharma <utkarsh4.sharma005@gmail.com>
//
// SPDX-License-Identifier: GPL-2.0-only

package test

import (
	"database/sql"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMigrationsSeedObligationTypesAndClassifications(t *testing.T) {
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	port := os.Getenv("DB_PORT")
	host := os.Getenv("DB_HOST")
	dbname := os.Getenv("DB_NAME") + "_migrations"

	dropTestDB(user, password, port, host, dbname)
	createTestDB(user, password, port, host, dbname)
	t.Cleanup(func() { dropTestDB(user, password, port, host, dbname) })
	runMigrations(user, password, port, host, dbname)

	conn, err := sql.Open("postgres", fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, conn.Close()) })

	queryAll := func(query string) []string {
		rows, err := conn.Query(query)
		require.NoError(t, err)
		defer func() { assert.NoError(t, rows.Close()) }()
		var values []string
		for rows.Next() {
			var v string
			require.NoError(t, rows.Scan(&v))
			values = append(values, v)
		}
		require.NoError(t, rows.Err())
		return values
	}

	assert.ElementsMatch(t,
		[]string{"OBLIGATION", "RISK", "RESTRICTION", "RIGHT"},
		queryAll("SELECT type FROM obligation_types WHERE active"))
	assert.ElementsMatch(t,
		[]string{"GREEN #00FF00", "WHITE #FFFFFF", "YELLOW #FFDE21", "RED #FF0000"},
		queryAll("SELECT classification || ' ' || color FROM obligation_classifications WHERE active"))
}
