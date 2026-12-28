// SPDX-FileCopyrightText: 2026 FOSSology contributors
//
// SPDX-License-Identifier: GPL-2.0-only

package models_test

import (
	"testing"

	"github.com/fossology/LicenseDb/pkg/models"
	"github.com/fossology/LicenseDb/pkg/validations"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLicenseImportDTOValidationAndConversion(t *testing.T) {
	require.NoError(t, validations.RegisterValidations())

	existingID := uuid.New()
	notes := "Updated notes only"

	t.Run("allows omitted fields when id is provided", func(t *testing.T) {
		dto := models.LicenseImportDTO{
			Id:    &existingID,
			Notes: &notes,
		}

		err := validations.Validate.Struct(&dto)
		assert.NoError(t, err)

		dbLicense := dto.ConvertToLicenseDB()
		assert.Equal(t, existingID, dbLicense.Id)
		assert.Nil(t, dbLicense.Shortname)
		assert.Nil(t, dbLicense.Fullname)
		assert.Nil(t, dbLicense.Text)
		assert.Nil(t, dbLicense.SpdxId)
		assert.Equal(t, &notes, dbLicense.Notes)
	})

	t.Run("requires shortname when id is omitted", func(t *testing.T) {
		fullname := "New License"
		dto := models.LicenseImportDTO{
			Fullname: &fullname,
		}

		err := validations.Validate.Struct(&dto)
		assert.Error(t, err)
	})

	t.Run("still validates optional fields when provided with id", func(t *testing.T) {
		invalidRisk := int64(6)
		dto := models.LicenseImportDTO{
			Id:   &existingID,
			Risk: &invalidRisk,
		}

		err := validations.Validate.Struct(&dto)
		assert.Error(t, err)
	})
}
