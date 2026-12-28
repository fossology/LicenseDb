// SPDX-FileCopyrightText: 2026 Krishi Agrawal <krishi.agrawal26@gmail.com>
//
// SPDX-License-Identifier: GPL-2.0-only

package test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fossology/LicenseDb/pkg/api"
	"github.com/fossology/LicenseDb/pkg/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestFilterLicense(t *testing.T) {
	loginAs(t, "admin")

	t.Run("filterByActive", func(t *testing.T) {
		w := makeRequest("GET", "/licenses?active=true", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.LicenseResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.GreaterOrEqual(t, len(res.Data), 0)
	})

	t.Run("filterByOSIApproved", func(t *testing.T) {
		w := makeRequest("GET", "/licenses?osiapproved=true", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.LicenseResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.GreaterOrEqual(t, len(res.Data), 0)
	})

	t.Run("filterByCopyleft", func(t *testing.T) {
		w := makeRequest("GET", "/licenses?copyleft=false", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.LicenseResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.GreaterOrEqual(t, len(res.Data), 0)
	})

	t.Run("filterBySpdxId", func(t *testing.T) {
		license := models.LicenseCreateDTO{
			Shortname: "TEST-FILTER-SPDX",
			Fullname:  "Test Filter SPDX License",
			Text:      "Test license text",
			Url:       ptr("https://example.com"),
			Notes:     ptr("Test notes"),
			Source:    ptr("test"),
			SpdxId:    "LicenseRef-TEST-FILTER-SPDX",
			Risk:      ptr(int64(1)),
		}
		createW := makeRequest("POST", "/licenses", license, true)
		assert.Equal(t, http.StatusCreated, createW.Code)

		w := makeRequest("GET", "/licenses?spdxid=LicenseRef-TEST-FILTER-SPDX", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.LicenseResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		if len(res.Data) > 0 {
			assert.Equal(t, license.SpdxId, res.Data[0].SpdxId)
		}
	})

	t.Run("filterWithPagination", func(t *testing.T) {
		w := makeRequest("GET", "/licenses?page=1&limit=5", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.LicenseResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.GreaterOrEqual(t, len(res.Data), 0)
		assert.NotNil(t, res.Meta)
	})

	t.Run("filterWithSorting", func(t *testing.T) {
		w := makeRequest("GET", "/licenses?sort_by=shortname&order_by=asc", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.LicenseResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.GreaterOrEqual(t, len(res.Data), 0)
	})

	t.Run("filterWithInvalidSortBy", func(t *testing.T) {
		w := makeRequest("GET", "/licenses?sort_by=invalid_field", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("searchRanksSpdxAboveFullnameAboveShortnameAboveText", func(t *testing.T) {
		spdxMatch := models.LicenseCreateDTO{
			Shortname: "ZZRANK-SPDX",
			Fullname:  "Unrelated Full Name Four",
			Text:      "text body unrelated to the search token",
			Notes:     ptr("Test notes"),
			Source:    ptr("test"),
			SpdxId:    "LicenseRef-ZZRANKTOKEN",
			Risk:      ptr(int64(1)),
		}
		fullnameMatch := models.LicenseCreateDTO{
			Shortname: "ZZRANK-FULL",
			Fullname:  "ZzRankToken Special License",
			Text:      "text body unrelated to the search token",
			Notes:     ptr("Test notes"),
			Source:    ptr("test"),
			SpdxId:    "LicenseRef-ZZRANK-FULL",
			Risk:      ptr(int64(1)),
		}
		shortnameMatch := models.LicenseCreateDTO{
			Shortname: "ZzRankToken-Short",
			Fullname:  "Unrelated Full Name Two",
			Text:      "text body unrelated to the search token",
			Notes:     ptr("Test notes"),
			Source:    ptr("test"),
			SpdxId:    "LicenseRef-ZZRANK-SHORT",
			Risk:      ptr(int64(1)),
		}
		textMatch := models.LicenseCreateDTO{
			Shortname: "ZZRANK-TEXT",
			Fullname:  "Unrelated Full Name Three",
			Text:      "this text body contains ZzRankToken inside it",
			Notes:     ptr("Test notes"),
			Source:    ptr("test"),
			SpdxId:    "LicenseRef-ZZRANK-TEXT",
			Risk:      ptr(int64(1)),
		}

		// Create in a shuffled order so a pass here can't be explained by insertion/id order.
		for _, lic := range []models.LicenseCreateDTO{textMatch, fullnameMatch, spdxMatch, shortnameMatch} {
			w := makeRequest("POST", "/licenses", lic, true)
			assert.Equal(t, http.StatusCreated, w.Code)
		}

		w := makeRequest("GET", "/licenses?search=ZzRankToken", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.LicenseResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}

		shortnames := make([]string, 0, len(res.Data))
		for _, l := range res.Data {
			shortnames = append(shortnames, l.Shortname)
		}
		assert.Equal(t, []string{"ZZRANK-SPDX", "ZZRANK-FULL", "ZzRankToken-Short", "ZZRANK-TEXT"}, shortnames,
			"spdx_id match should rank above fullname match, above shortname match, above text match")
	})

	t.Run("searchCombinesWithOtherFiltersUsingAnd", func(t *testing.T) {
		// The search matches created above are all active, so requiring active=false
		// alongside the search term must yield no results if search and active are
		// correctly ANDed (and the OR inside the search clause is parenthesized).
		w := makeRequest("GET", "/licenses?search=ZzRankToken&active=false", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.LicenseResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, 0, len(res.Data))
	})

	t.Run("searchWithNoMatches", func(t *testing.T) {
		w := makeRequest("GET", "/licenses?search=ThisTermShouldNotMatchAnyLicenseAtAll", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.LicenseResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, 0, len(res.Data))
	})

	t.Run("searchIsPaginated", func(t *testing.T) {
		w := makeRequest("GET", "/licenses?search=ZzRankToken&page=1&limit=2", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.LicenseResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, 2, len(res.Data))
		assert.NotNil(t, res.Meta)
		assert.Equal(t, 4, res.Meta.ResourceCount)
	})
}

func TestExportLicenses(t *testing.T) {
	t.Run("exportSuccess", func(t *testing.T) {
		w := makeRequest("GET", "/licenses/export", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var licenses []models.LicenseResponseDTO
		if err := json.Unmarshal(w.Body.Bytes(), &licenses); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.GreaterOrEqual(t, len(licenses), 0)
		assert.Contains(t, w.Header().Get("Content-Disposition"), "license-export")
	})
}

func TestGetAllLicensePreviews(t *testing.T) {
	t.Run("getActivePreviews", func(t *testing.T) {
		w := makeRequest("GET", "/licenses/preview?active=true", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.LicensePreviewResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
		assert.GreaterOrEqual(t, len(res.Licenses), 0)
	})

	t.Run("getInactivePreviews", func(t *testing.T) {
		w := makeRequest("GET", "/licenses/preview?active=false", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.LicensePreviewResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
	})

	t.Run("getPreviewsWithInvalidActive", func(t *testing.T) {
		w := makeRequest("GET", "/licenses/preview?active=invalid", nil, true)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestImportLicenses(t *testing.T) {
	t.Run("importSuccess", func(t *testing.T) {
		licenses := []models.LicenseImportDTO{
			{
				Shortname: ptr("IMPORT-TEST-1"),
				Fullname:  ptr("Import Test License 1"),
				Text:      ptr("Test license text for import"),
				Url:       ptr("https://example.com/import1"),
				Notes:     ptr("Test notes for import"),
				Source:    ptr("test"),
				SpdxId:    ptr("LicenseRef-IMPORT-TEST-1"),
				Risk:      ptr(int64(2)),
			},
		}

		jsonData, err := json.Marshal(licenses)
		assert.NoError(t, err)

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("file", "licenses.json")
		assert.NoError(t, err)
		_, err = part.Write(jsonData)
		assert.NoError(t, err)
		assert.NoError(t, writer.Close())

		fullPath := baseURL + "/licenses/import"
		req := httptest.NewRequest("POST", fullPath, body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+AuthToken)
		w := httptest.NewRecorder()
		api.Router().ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ImportLicensesResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
		assert.GreaterOrEqual(t, len(res.Data), 0)
	})

	t.Run("importWithInvalidFile", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("file", "licenses.txt")
		assert.NoError(t, err)
		_, err = part.Write([]byte("not json"))
		assert.NoError(t, err)
		assert.NoError(t, writer.Close())

		fullPath := baseURL + "/licenses/import"
		req := httptest.NewRequest("POST", fullPath, body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+AuthToken)
		w := httptest.NewRecorder()
		api.Router().ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("importWithoutFile", func(t *testing.T) {
		w := makeRequest("POST", "/licenses/import", nil, true)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("importWithObligations", func(t *testing.T) {
		// Create a dummy obligation first
		dto := models.ObligationCreateDTO{
			Topic:          "test-topic-license-import",
			Type:           "RIGHT",
			Text:           "some text",
			Classification: "GREEN",
			Comment:        ptr("try to link obligations to a license in POST request"),
			Active:         ptr(true),
			TextUpdatable:  ptr(false),
			Category:       "GENERAL",
			ExternalRef: models.ObligationSchemaExtension{
				ObligationExplanation: ptr("this is a test explaination to test the external ref functionality"),
			},
		}
		wObligation := makeRequest("POST", "/obligations", dto, true)
		assert.Equal(t, http.StatusCreated, wObligation.Code, "Failed to create test obligation")

		var obligationRes models.ObligationResponse
		err := json.Unmarshal(wObligation.Body.Bytes(), &obligationRes)
		assert.NoError(t, err, "Failed to unmarshal obligation response")
		assert.NotEmpty(t, obligationRes, "Obligation response data is empty")
		createdObligationID := obligationRes.Data[0].Id

		licenses := []models.LicenseImportDTO{
			{
				Shortname:     ptr("IMPORT-TEST-OBL"),
				Fullname:      ptr("Import Test License OBL"),
				Text:          ptr("Test license text for import"),
				Url:           ptr("https://example.com/import1"),
				Notes:         ptr("Test notes for import"),
				Source:        ptr("test"),
				SpdxId:        ptr("LicenseRef-IMPORT-TEST-OBL"),
				Risk:          ptr(int64(2)),
				ObligationIds: ptr([]uuid.UUID{createdObligationID}),
			},
		}

		jsonData, err := json.Marshal(licenses)
		assert.NoError(t, err)

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("file", "licenses.json")
		assert.NoError(t, err)
		_, err = part.Write(jsonData)
		assert.NoError(t, err)
		assert.NoError(t, writer.Close())

		fullPath := baseURL + "/licenses/import"
		req := httptest.NewRequest("POST", fullPath, body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+AuthToken)
		w := httptest.NewRecorder()
		api.Router().ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ImportLicensesResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
		assert.GreaterOrEqual(t, len(res.Data), 0)
	})

	t.Run("importNewLicenseWithId", func(t *testing.T) {
		// Create a dummy obligation first
		dto := models.ObligationCreateDTO{
			Topic:          "test-topic-license-import-id",
			Type:           "RIGHT",
			Text:           "some text",
			Classification: "GREEN",
			Comment:        ptr("try to link obligations to a license in POST request"),
			Active:         ptr(true),
			TextUpdatable:  ptr(false),
			Category:       "GENERAL",
			ExternalRef: models.ObligationSchemaExtension{
				ObligationExplanation: ptr("this is a test explaination to test the external ref functionality"),
			},
		}
		wObligation := makeRequest("POST", "/obligations", dto, true)
		assert.Equal(t, http.StatusCreated, wObligation.Code, "Failed to create test obligation")

		var obligationRes models.ObligationResponse
		err := json.Unmarshal(wObligation.Body.Bytes(), &obligationRes)
		assert.NoError(t, err, "Failed to unmarshal obligation response")
		assert.NotEmpty(t, obligationRes, "Obligation response data is empty")
		createdObligationID := obligationRes.Data[0].Id

		licenses := []models.LicenseImportDTO{
			{
				Id:            ptr(uuid.New()),
				Shortname:     ptr("IMPORT-TEST-OBL-ID"),
				Fullname:      ptr("Import Test License OBL"),
				Text:          ptr("Test license text for import"),
				Url:           ptr("https://example.com/import1"),
				Notes:         ptr("Test notes for import"),
				Source:        ptr("test"),
				SpdxId:        ptr("LicenseRef-IMPORT-TEST-OBL"),
				Risk:          ptr(int64(2)),
				ObligationIds: ptr([]uuid.UUID{createdObligationID}),
			},
		}

		jsonData, err := json.Marshal(licenses)
		assert.NoError(t, err)

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("file", "licenses.json")
		assert.NoError(t, err)
		_, err = part.Write(jsonData)
		assert.NoError(t, err)
		assert.NoError(t, writer.Close())

		fullPath := baseURL + "/licenses/import"
		req := httptest.NewRequest("POST", fullPath, body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+AuthToken)
		w := httptest.NewRecorder()
		api.Router().ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ImportLicensesResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
		assert.GreaterOrEqual(t, len(res.Data), 0)
	})

	t.Run("importUpdateExistingLicense", func(t *testing.T) {
		license := models.LicenseCreateDTO{
			Shortname: "MIT1-UpdateExisting",
			Fullname:  "MIT License",
			Text:      `MIT1 License copyright (c) <year> <copyright holders> Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions: The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.`,
			Url:       ptr("https://opensource.org/licenses/MIT"),
			Notes:     ptr("This license is OSI approved."),
			Source:    ptr("spdx"),
			SpdxId:    "LicenseRef-MIT1-UpdateExisting",
			Risk:      ptr(int64(2)),
		}
		wLicense := makeRequest("POST", "/licenses", license, true)
		assert.Equal(t, http.StatusCreated, wLicense.Code)
		var licenseRes models.LicenseResponse
		if err := json.Unmarshal(wLicense.Body.Bytes(), &licenseRes); err != nil {
			t.Errorf("Error unmarshalling response: %v", err)
			return
		}
		if len(licenseRes.Data) == 0 {
			t.Fatal("Response data is empty, cannot validate fields")
		}
		createdLicenseID := licenseRes.Data[0].Id

		dto := models.ObligationCreateDTO{
			Topic:          "test-topic-license-import-existing",
			Type:           "RIGHT",
			Text:           "some text",
			Classification: "GREEN",
			Comment:        ptr("try to link obligations to a license in POST request"),
			Active:         ptr(true),
			TextUpdatable:  ptr(false),
			Category:       "GENERAL",
			ExternalRef: models.ObligationSchemaExtension{
				ObligationExplanation: ptr("this is a test explaination to test the external ref functionality"),
			},
		}
		wObligation := makeRequest("POST", "/obligations", dto, true)
		assert.Equal(t, http.StatusCreated, wObligation.Code, "Failed to create test obligation")

		var obligationRes models.ObligationResponse
		err := json.Unmarshal(wObligation.Body.Bytes(), &obligationRes)
		assert.NoError(t, err, "Failed to unmarshal obligation response")
		assert.NotEmpty(t, obligationRes, "Obligation response data is empty")
		createdObligationID := obligationRes.Data[0].Id

		licenses := []models.LicenseImportDTO{
			{
				Id:            ptr(createdLicenseID),
				Shortname:     ptr("IMPORT-TEST-OBL-ID"),
				Fullname:      ptr("Import Test License OBL"),
				Text:          ptr("Test license text for import"),
				Url:           ptr("https://example.com/import1"),
				Notes:         ptr("Test notes for import"),
				Source:        ptr("test"),
				SpdxId:        ptr("LicenseRef-IMPORT-TEST-OBL"),
				Risk:          ptr(int64(2)),
				ObligationIds: ptr([]uuid.UUID{createdObligationID}),
			},
		}

		jsonData, err := json.Marshal(licenses)
		assert.NoError(t, err)

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("file", "licenses.json")
		assert.NoError(t, err)
		_, err = part.Write(jsonData)
		assert.NoError(t, err)
		assert.NoError(t, writer.Close())

		fullPath := baseURL + "/licenses/import"
		req := httptest.NewRequest("POST", fullPath, body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+AuthToken)
		w := httptest.NewRecorder()
		api.Router().ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ImportLicensesResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
		assert.GreaterOrEqual(t, len(res.Data), 0)
	})

	t.Run("importLicenseWithNonExistentObligationAssociation", func(t *testing.T) {
		licenses := []models.LicenseImportDTO{
			{
				Shortname:     ptr("IMPORT-TEST-OBL-ID-NON-LICENSE"),
				Fullname:      ptr("Import Test License OBL"),
				Text:          ptr("Test license text for import"),
				Url:           ptr("https://example.com/import1"),
				Notes:         ptr("Test notes for import"),
				Source:        ptr("test"),
				SpdxId:        ptr("LicenseRef-IMPORT-TEST-OBL"),
				Risk:          ptr(int64(2)),
				ObligationIds: ptr([]uuid.UUID{uuid.New()}),
			},
		}

		jsonData, err := json.Marshal(licenses)
		assert.NoError(t, err)

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("file", "licenses.json")
		assert.NoError(t, err)
		_, err = part.Write(jsonData)
		assert.NoError(t, err)
		assert.NoError(t, writer.Close())

		fullPath := baseURL + "/licenses/import"
		req := httptest.NewRequest("POST", fullPath, body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+AuthToken)
		w := httptest.NewRecorder()
		api.Router().ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ImportLicensesResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
		assert.GreaterOrEqual(t, len(res.Data), 0)
	})

	t.Run("importUpdateExistingLicensePartialFields", func(t *testing.T) {
		createReq := models.LicenseCreateDTO{
			Shortname:     "MIT1-PartialImport",
			Fullname:      "MIT Partial Import License",
			Text:          "Original MIT partial import license text",
			Url:           ptr("https://opensource.org/licenses/MIT"),
			Copyleft:      ptr(false),
			OSIapproved:   ptr(true),
			Notes:         ptr("Initial notes"),
			TextUpdatable: ptr(false),
			Active:        ptr(true),
			Source:        ptr("spdx"),
			SpdxId:        "LicenseRef-MIT1-PartialImport",
			Risk:          ptr(int64(2)),
			ExternalRef: models.LicenseDBSchemaExtension{
				LicenseSuffix:      ptr("suffix-1"),
				LicenseExplanation: ptr("explanation-1"),
			},
		}
		wCreate := makeRequest("POST", "/licenses", createReq, true)
		assert.Equal(t, http.StatusCreated, wCreate.Code)

		var createRes models.LicenseResponse
		err := json.Unmarshal(wCreate.Body.Bytes(), &createRes)
		assert.NoError(t, err)
		if !assert.NotEmpty(t, createRes.Data) {
			return
		}
		createdID := createRes.Data[0].Id

		partialPayload := []map[string]interface{}{
			{
				"id":    createdID,
				"notes": "Updated notes only",
			},
		}
		importRes := postLicenseImportJSON(t, partialPayload)
		assert.Equal(t, http.StatusOK, importRes.Status)
		if assert.Len(t, importRes.Data, 1) {
			entry, ok := importRes.Data[0].(map[string]interface{})
			if assert.True(t, ok) {
				assert.Equal(t, float64(http.StatusOK), entry["status"])
				assert.Equal(t, createdID.String(), entry["id"])
				assert.Equal(t, createReq.Shortname, entry["shortname"])
			}
		}

		stored := fetchLicenseByID(t, createdID)
		assert.Equal(t, "Updated notes only", stored.Notes)
		assert.Equal(t, createReq.Shortname, stored.Shortname)
		assert.Equal(t, createReq.Fullname, stored.Fullname)
		assert.Equal(t, createReq.Text, stored.Text)
		assert.Equal(t, *createReq.Url, stored.Url)
		assert.Equal(t, *createReq.Copyleft, stored.Copyleft)
		assert.Equal(t, *createReq.OSIapproved, stored.OSIapproved)
		assert.Equal(t, *createReq.TextUpdatable, stored.TextUpdatable)
		assert.Equal(t, *createReq.Active, stored.Active)
		assert.Equal(t, *createReq.Source, stored.Source)
		assert.Equal(t, createReq.SpdxId, stored.SpdxId)
		assert.Equal(t, *createReq.Risk, stored.Risk)
		if assert.NotNil(t, stored.ExternalRef.LicenseSuffix) {
			assert.Equal(t, "suffix-1", *stored.ExternalRef.LicenseSuffix)
		}
		if assert.NotNil(t, stored.ExternalRef.LicenseExplanation) {
			assert.Equal(t, "explanation-1", *stored.ExternalRef.LicenseExplanation)
		}

		externalRefPayload := []map[string]interface{}{
			{
				"id": createdID,
				"external_ref": map[string]interface{}{
					"license_suffix": "suffix-2",
				},
			},
		}
		extRes := postLicenseImportJSON(t, externalRefPayload)
		assert.Equal(t, http.StatusOK, extRes.Status)
		if assert.Len(t, extRes.Data, 1) {
			entry, ok := extRes.Data[0].(map[string]interface{})
			if assert.True(t, ok) {
				assert.Equal(t, float64(http.StatusOK), entry["status"])
			}
		}

		afterExt := fetchLicenseByID(t, createdID)
		assert.Equal(t, "Updated notes only", afterExt.Notes)
		if assert.NotNil(t, afterExt.ExternalRef.LicenseSuffix) {
			assert.Equal(t, "suffix-2", *afterExt.ExternalRef.LicenseSuffix)
		}
		if assert.NotNil(t, afterExt.ExternalRef.LicenseExplanation) {
			assert.Equal(t, "explanation-1", *afterExt.ExternalRef.LicenseExplanation)
		}

		blockedTextPayload := []map[string]interface{}{
			{
				"id":   createdID,
				"text": "Should not update when text_updatable is false",
			},
		}
		blockedRes := postLicenseImportJSON(t, blockedTextPayload)
		assert.Equal(t, http.StatusOK, blockedRes.Status)
		if assert.Len(t, blockedRes.Data, 1) {
			entry, ok := blockedRes.Data[0].(map[string]interface{})
			if assert.True(t, ok) {
				assert.Equal(t, float64(http.StatusInternalServerError), entry["status"])
			}
		}

		afterBlocked := fetchLicenseByID(t, createdID)
		assert.Equal(t, createReq.Text, afterBlocked.Text)
	})

	t.Run("importCreateMissingShortnameFails", func(t *testing.T) {
		missingShortnamePayload := []map[string]interface{}{
			{
				"fullname": "Missing Shortname License",
				"text":     "Text without shortname",
				"spdx_id":  "LicenseRef-MISSING-SHORTNAME",
			},
		}
		res := postLicenseImportJSON(t, missingShortnamePayload)
		assert.Equal(t, http.StatusOK, res.Status)
		if assert.Len(t, res.Data, 1) {
			entry, ok := res.Data[0].(map[string]interface{})
			if assert.True(t, ok) {
				assert.Equal(t, float64(http.StatusInternalServerError), entry["status"])
			}
		}

		newIDMissingShortnamePayload := []map[string]interface{}{
			{
				"id":       uuid.New(),
				"fullname": "Missing Shortname With ID License",
				"text":     "Text without shortname",
				"spdx_id":  "LicenseRef-MISSING-SHORTNAME-ID",
			},
		}
		resWithID := postLicenseImportJSON(t, newIDMissingShortnamePayload)
		assert.Equal(t, http.StatusOK, resWithID.Status)
		if assert.Len(t, resWithID.Data, 1) {
			entry, ok := resWithID.Data[0].(map[string]interface{})
			if assert.True(t, ok) {
				assert.Equal(t, float64(http.StatusInternalServerError), entry["status"])
			}
		}
	})
}

func postLicenseImportJSON(t *testing.T, payload interface{}) models.ImportLicensesResponse {
	t.Helper()

	jsonData, err := json.Marshal(payload)
	assert.NoError(t, err)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "licenses.json")
	assert.NoError(t, err)
	_, err = part.Write(jsonData)
	assert.NoError(t, err)
	assert.NoError(t, writer.Close())

	fullPath := baseURL + "/licenses/import"
	req := httptest.NewRequest("POST", fullPath, body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+AuthToken)
	w := httptest.NewRecorder()
	api.Router().ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var res models.ImportLicensesResponse
	err = json.Unmarshal(w.Body.Bytes(), &res)
	assert.NoError(t, err)
	return res
}

func fetchLicenseByID(t *testing.T, id uuid.UUID) models.LicenseResponseDTO {
	t.Helper()

	w := makeRequest("GET", "/licenses/"+id.String(), nil, true)
	assert.Equal(t, http.StatusOK, w.Code)

	var res models.LicenseResponse
	err := json.Unmarshal(w.Body.Bytes(), &res)
	assert.NoError(t, err)
	if !assert.NotEmpty(t, res.Data) {
		t.Fatalf("expected license %s in response", id)
	}
	return res.Data[0]
}

func TestGetSimilarLicenses(t *testing.T) {
	t.Run("findSimilarLicenses", func(t *testing.T) {
		similarityReq := models.SimilarityRequest{
			Text: "MIT License\n\nCopyright (c) <year> <copyright holders>\n\nPermission is hereby granted",
		}

		w := makeRequest("POST", "/licenses/similarity", similarityReq, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ApiResponse[[]models.SimilarLicense]
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
		if res.Data != nil {
			assert.GreaterOrEqual(t, len(res.Data), 0)
		}
	})

	t.Run("findSimilarWithEmptyText", func(t *testing.T) {
		similarityReq := models.SimilarityRequest{
			Text: "",
		}

		w := makeRequest("POST", "/licenses/similarity", similarityReq, true)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("findSimilarWithInvalidJSON", func(t *testing.T) {
		w := makeRequest("POST", "/licenses/similarity", []byte("invalid json"), true)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
