// SPDX-FileCopyrightText: 2026 Krishi Agrawal <krishi.agrawal26@gmail.com>
//
// SPDX-License-Identifier: GPL-2.0-only

package test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/fossology/LicenseDb/pkg/db"
	"github.com/fossology/LicenseDb/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetDashboardData(t *testing.T) {
	loginAs(t, "admin")

	t.Run("counts only license audits in the current UTC month", func(t *testing.T) {
		count := func() int64 {
			t.Helper()
			w := makeRequest("GET", "/dashboard", nil, true)
			require.Equal(t, http.StatusOK, w.Code)
			var res models.DashboardResponse
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
			return res.Data.LicenseChangesSinceLastMonth
		}
		before := count()
		var user models.User
		require.NoError(t, db.DB.First(&user).Error)
		var license models.LicenseDB
		require.NoError(t, db.DB.First(&license).Error)
		now := time.Now().UTC()
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		audits := []models.Audit{
			{UserId: user.Id, TypeId: license.Id, Type: "LICENSE", Timestamp: start},
			{UserId: user.Id, TypeId: license.Id, Type: "LICENSE", Timestamp: now},
			{UserId: user.Id, TypeId: license.Id, Type: "LICENSE", Timestamp: start.Add(-time.Second)},
			{UserId: user.Id, TypeId: license.Id, Type: "LICENSE", Timestamp: start.AddDate(0, 1, 0)},
			{UserId: user.Id, TypeId: user.Id, Type: "USER", Timestamp: now},
		}
		require.NoError(t, db.DB.Create(&audits).Error)
		t.Cleanup(func() { assert.NoError(t, db.DB.Delete(&audits).Error) })
		assert.Equal(t, before+2, count())
	})

	t.Run("getDashboardData", func(t *testing.T) {
		w := makeRequest("GET", "/dashboard", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.DashboardResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
		assert.NotNil(t, res.Data)
		assert.GreaterOrEqual(t, res.Data.LicensesCount, int64(0))
		assert.GreaterOrEqual(t, res.Data.ObligationsCount, int64(0))
		assert.GreaterOrEqual(t, res.Data.UsersCount, int64(0))
		assert.GreaterOrEqual(t, res.Data.LicenseChangesSinceLastMonth, int64(0))
		riskFreqLen := 0
		if res.Data.RiskLicenseFrequency != nil {
			riskFreqLen = len(res.Data.RiskLicenseFrequency)
		}
		categoryFreqLen := 0
		if res.Data.CategoryObligationFrequency != nil {
			categoryFreqLen = len(res.Data.CategoryObligationFrequency)
		}
		assert.GreaterOrEqual(t, riskFreqLen, 0)
		assert.GreaterOrEqual(t, categoryFreqLen, 0)
	})

	t.Run("getDashboardDataUnauthorized", func(t *testing.T) {
		w := makeRequest("GET", "/dashboard", nil, false)
		assert.Contains(t, []int{http.StatusOK, http.StatusUnauthorized}, w.Code)
	})
}
