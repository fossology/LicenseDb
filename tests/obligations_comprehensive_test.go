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

func TestGetAllObligation(t *testing.T) {
	loginAs(t, "admin")

	t.Run("getAllActiveObligations", func(t *testing.T) {
		w := makeRequest("GET", "/obligations?active=true", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ObligationResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
		assert.GreaterOrEqual(t, len(res.Data), 0)
	})

	t.Run("getAllObligationsWithPagination", func(t *testing.T) {
		w := makeRequest("GET", "/obligations?page=1&limit=5", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ObligationResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
		assert.NotNil(t, res.Meta)
	})

	t.Run("getAllObligationsWithOrderBy", func(t *testing.T) {
		w := makeRequest("GET", "/obligations?order_by=desc", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ObligationResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
	})

	t.Run("searchRanksTopicAboveText", func(t *testing.T) {
		topicMatch := models.ObligationCreateDTO{
			Topic:          "ZZObRankToken Topic",
			Type:           "RIGHT",
			Text:           "text body unrelated to the search token",
			Classification: "GREEN",
			Comment:        ptr("search rank test: topic match"),
			Active:         ptr(true),
			TextUpdatable:  ptr(false),
			Category:       "GENERAL",
		}
		textMatch := models.ObligationCreateDTO{
			Topic:          "Unrelated Topic Name",
			Type:           "RIGHT",
			Text:           "this text body contains ZZObRankToken inside it",
			Classification: "GREEN",
			Comment:        ptr("search rank test: text match"),
			Active:         ptr(true),
			TextUpdatable:  ptr(false),
			Category:       "GENERAL",
		}

		// Create in a shuffled order so a pass here can't be explained by insertion/id order.
		for _, ob := range []models.ObligationCreateDTO{textMatch, topicMatch} {
			w := makeRequest("POST", "/obligations", ob, true)
			assert.Equal(t, http.StatusCreated, w.Code)
		}

		w := makeRequest("GET", "/obligations?search=ZZObRankToken", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ObligationResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}

		topics := make([]string, 0, len(res.Data))
		for _, o := range res.Data {
			topics = append(topics, o.Topic)
		}
		assert.Equal(t, []string{"ZZObRankToken Topic", "Unrelated Topic Name"}, topics,
			"topic match should rank above text match")
	})

	t.Run("searchCombinesWithOtherFiltersUsingAnd", func(t *testing.T) {
		// The search matches created above are all active, so requiring active=false
		// alongside the search term must yield no results if search and active are
		// correctly ANDed (and the OR inside the search clause is parenthesized).
		w := makeRequest("GET", "/obligations?search=ZZObRankToken&active=false", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ObligationResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, 0, len(res.Data))
	})

	t.Run("searchWithNoMatches", func(t *testing.T) {
		w := makeRequest("GET", "/obligations?search=ThisTermShouldNotMatchAnyObligationAtAll", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ObligationResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, 0, len(res.Data))
	})

	t.Run("searchIsPaginated", func(t *testing.T) {
		w := makeRequest("GET", "/obligations?search=ZZObRankToken&page=1&limit=1", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ObligationResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, 1, len(res.Data))
		assert.NotNil(t, res.Meta)
		assert.Equal(t, 2, res.Meta.ResourceCount)
	})
}

func TestGetObligation(t *testing.T) {
	dto := models.ObligationCreateDTO{
		Topic:          "test-get-obligation",
		Type:           "RIGHT",
		Text:           "Test obligation text",
		Classification: "GREEN",
		Comment:        ptr("Test comment"),
		Active:         ptr(true),
		TextUpdatable:  ptr(false),
		Category:       "GENERAL",
	}
	createW := makeRequest("POST", "/obligations", dto, true)
	assert.Equal(t, http.StatusCreated, createW.Code)

	var createRes models.ObligationResponse
	if err := json.Unmarshal(createW.Body.Bytes(), &createRes); err != nil {
		t.Fatalf("Failed to parse create response: %v", err)
	}
	if len(createRes.Data) == 0 {
		t.Fatal("No obligation returned in create response")
	}
	obligationId := createRes.Data[0].Id

	t.Run("getExistingObligation", func(t *testing.T) {
		w := makeRequest("GET", "/obligations/"+obligationId.String(), nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ObligationResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		if len(res.Data) > 0 {
			assert.Equal(t, dto.Topic, res.Data[0].Topic)
		}
	})

	t.Run("getNonExistingObligation", func(t *testing.T) {
		w := makeRequest("GET", "/obligations/"+uuid.New().String(), nil, true)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("getObligationWithInvalidId", func(t *testing.T) {
		w := makeRequest("GET", "/obligations/invalid-id", nil, true)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestGetAllObligationPreviews(t *testing.T) {
	t.Run("getActivePreviews", func(t *testing.T) {
		w := makeRequest("GET", "/obligations/preview?active=true", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ObligationPreviewResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
		assert.GreaterOrEqual(t, len(res.Data), 0)
	})

	t.Run("getPreviewsWithInvalidActive", func(t *testing.T) {
		w := makeRequest("GET", "/obligations/preview?active=invalid", nil, true)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestGetObligationAudits(t *testing.T) {
	dto := models.ObligationCreateDTO{
		Topic:          "test-audit-obligation",
		Type:           "RIGHT",
		Text:           "Test obligation text",
		Classification: "GREEN",
		Comment:        ptr("Test comment"),
		Active:         ptr(true),
		TextUpdatable:  ptr(false),
		Category:       "GENERAL",
	}
	createW := makeRequest("POST", "/obligations", dto, true)
	assert.Equal(t, http.StatusCreated, createW.Code)

	var createRes models.ObligationResponse
	if err := json.Unmarshal(createW.Body.Bytes(), &createRes); err != nil {
		t.Fatalf("Failed to parse create response: %v", err)
	}
	if len(createRes.Data) == 0 {
		t.Fatal("No obligation returned in create response")
	}
	obligationId := createRes.Data[0].Id

	t.Run("getObligationAudits", func(t *testing.T) {
		w := makeRequest("GET", "/obligations/"+obligationId.String()+"/audits", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.AuditResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
		assert.GreaterOrEqual(t, len(res.Data), 0)
	})

	t.Run("getObligationAuditsWithPagination", func(t *testing.T) {
		w := makeRequest("GET", "/obligations/"+obligationId.String()+"/audits?page=1&limit=5", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.AuditResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
	})

	t.Run("getAuditsForNonExistingObligation", func(t *testing.T) {
		w := makeRequest("GET", "/obligations/"+uuid.New().String()+"/audits", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.AuditResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
		assert.Equal(t, 0, len(res.Data))
	})
}

func TestExportObligations(t *testing.T) {
	t.Run("exportSuccess", func(t *testing.T) {
		w := makeRequest("GET", "/obligations/export", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var obligations []models.ObligationResponseDTO
		if err := json.Unmarshal(w.Body.Bytes(), &obligations); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.GreaterOrEqual(t, len(obligations), 0)
		assert.Contains(t, w.Header().Get("Content-Disposition"), "obligations-export")
	})
}

func TestImportObligations(t *testing.T) {
	t.Run("importSuccess", func(t *testing.T) {
		licenseW := makeRequest("GET", "/licenses", nil, true)
		assert.Equal(t, http.StatusOK, licenseW.Code)

		var licenseRes models.LicenseResponse
		if err := json.Unmarshal(licenseW.Body.Bytes(), &licenseRes); err != nil {
			t.Fatalf("Failed to parse license response: %v", err)
		}

		var licenseId *uuid.UUID
		if len(licenseRes.Data) > 0 {
			licenseId = &licenseRes.Data[0].Id
		}

		obligations := []models.ObligationFileDTO{
			{
				Topic:          ptr("IMPORT-OBLIGATION-1"),
				Type:           ptr("RIGHT"),
				Text:           ptr("Test obligation text for import"),
				Classification: ptr("GREEN"),
				Comment:        ptr("Test comment"),
				Active:         ptr(true),
				TextUpdatable:  ptr(false),
				Category:       ptr("GENERAL"),
			},
		}

		if licenseId != nil {
			obligations[0].LicenseIds = &[]uuid.UUID{*licenseId}
		}

		jsonData, err := json.Marshal(obligations)
		assert.NoError(t, err)

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("file", "obligations.json")
		assert.NoError(t, err)
		_, err = part.Write(jsonData)
		assert.NoError(t, err)
		assert.NoError(t, writer.Close())

		fullPath := baseURL + "/obligations/import"
		req := httptest.NewRequest("POST", fullPath, body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+AuthToken)
		w := httptest.NewRecorder()
		api.Router().ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ImportObligationsResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
	})

	t.Run("importWithInvalidFile", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("file", "obligations.txt")
		assert.NoError(t, err)
		_, err = part.Write([]byte("not json"))
		assert.NoError(t, err)
		assert.NoError(t, writer.Close())

		fullPath := baseURL + "/obligations/import"
		req := httptest.NewRequest("POST", fullPath, body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+AuthToken)
		w := httptest.NewRecorder()
		api.Router().ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("importWithoutFile", func(t *testing.T) {
		fullPath := baseURL + "/obligations/import"
		req := httptest.NewRequest("POST", fullPath, nil)
		req.Header.Set("Authorization", "Bearer "+AuthToken)
		w := httptest.NewRecorder()
		api.Router().ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("importSuccessUpdateExistingLicense", func(t *testing.T) {
		licenseW := makeRequest("GET", "/licenses", nil, true)
		assert.Equal(t, http.StatusOK, licenseW.Code)

		var licenseRes models.LicenseResponse
		if err := json.Unmarshal(licenseW.Body.Bytes(), &licenseRes); err != nil {
			t.Fatalf("Failed to parse license response: %v", err)
		}

		var licenseId *uuid.UUID
		if len(licenseRes.Data) > 0 {
			licenseId = &licenseRes.Data[0].Id
		}

		obligations := []models.ObligationFileDTO{
			{
				Id:             ptr(uuid.New()),
				Topic:          ptr("IMPORT-OBLIGATION-1"),
				Type:           ptr("RIGHT"),
				Text:           ptr("Test obligation text for import"),
				Classification: ptr("GREEN"),
				Comment:        ptr("Test comment"),
				Active:         ptr(true),
				TextUpdatable:  ptr(false),
				Category:       ptr("GENERAL"),
			},
		}

		if licenseId != nil {
			obligations[0].LicenseIds = &[]uuid.UUID{*licenseId}
		}

		jsonData, err := json.Marshal(obligations)
		assert.NoError(t, err)

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("file", "obligations.json")
		assert.NoError(t, err)
		_, err = part.Write(jsonData)
		assert.NoError(t, err)
		assert.NoError(t, writer.Close())

		fullPath := baseURL + "/obligations/import"
		req := httptest.NewRequest("POST", fullPath, body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+AuthToken)
		w := httptest.NewRecorder()
		api.Router().ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ImportObligationsResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
	})

	t.Run("importSuccessUpdateExistingObligation", func(t *testing.T) {
		licenseW := makeRequest("GET", "/licenses", nil, true)
		assert.Equal(t, http.StatusOK, licenseW.Code)

		var licenseRes models.LicenseResponse
		if err := json.Unmarshal(licenseW.Body.Bytes(), &licenseRes); err != nil {
			t.Fatalf("Failed to parse license response: %v", err)
		}

		var licenseId *uuid.UUID
		if len(licenseRes.Data) > 0 {
			licenseId = &licenseRes.Data[0].Id
		}

		dto := models.ObligationCreateDTO{
			Topic:          "test-import-topic",
			Type:           "RIGHT",
			Text:           "test text for import",
			Classification: "GREEN",
			Comment:        ptr("unit test comment"),
			Active:         ptr(true),
			TextUpdatable:  ptr(false),
			Category:       "GENERAL",
			ExternalRef: models.ObligationSchemaExtension{
				ObligationExplanation: ptr("this is a test explaination to test the external ref functionality"),
			},
			LicenseIds: []uuid.UUID{*licenseId},
		}
		id := assertObligationCreated(t, dto)

		licenseId = &licenseRes.Data[1].Id
		obligations := []models.ObligationFileDTO{
			{
				Id:             ptr(id),
				Topic:          ptr("IMPORT-OBLIGATION-UPDATE"),
				Type:           ptr("RIGHT"),
				Text:           ptr("Test obligation text for import"),
				Classification: ptr("GREEN"),
				Comment:        ptr("Test comment"),
				Active:         ptr(true),
				TextUpdatable:  ptr(false),
				Category:       ptr("GENERAL"),
				LicenseIds:     &[]uuid.UUID{*licenseId},
			},
		}

		jsonData, err := json.Marshal(obligations)
		assert.NoError(t, err)

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("file", "obligations.json")
		assert.NoError(t, err)
		_, err = part.Write(jsonData)
		assert.NoError(t, err)
		assert.NoError(t, writer.Close())

		fullPath := baseURL + "/obligations/import"
		req := httptest.NewRequest("POST", fullPath, body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+AuthToken)
		w := httptest.NewRecorder()
		api.Router().ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ImportObligationsResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Errorf("Error unmarshalling JSON: %v", err)
			return
		}
		assert.Equal(t, http.StatusOK, res.Status)
	})
}

func TestImportObligationsChangelog(t *testing.T) {
	loginAs(t, "admin")

	w := makeRequest("GET", "/licenses?limit=1", nil, true)
	assert.Equal(t, http.StatusOK, w.Code)
	var licenses models.LicenseResponse
	if err := json.Unmarshal(w.Body.Bytes(), &licenses); err != nil {
		t.Fatalf("Error unmarshalling JSON: %v", err)
	}
	if len(licenses.Data) == 0 {
		t.Fatal("expected at least one license")
	}
	licenseId := licenses.Data[0].Id

	getAudits := func(t *testing.T, id uuid.UUID) []models.Audit {
		w := makeRequest("GET", "/obligations/"+id.String()+"/audits", nil, true)
		assert.Equal(t, http.StatusOK, w.Code)
		var res models.AuditResponse
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Fatalf("Error unmarshalling JSON: %v", err)
		}
		return res.Data
	}

	tests := []struct {
		name   string
		modify func(ob *models.ObligationFileDTO)
		// expected maps a changelog field to its old and new values.
		expected map[string][2]string
	}{
		{
			name:     "unchangedImportAddsNoAudit",
			modify:   func(ob *models.ObligationFileDTO) {},
			expected: map[string][2]string{},
		},
		{
			name: "typeAndClassificationChangesAreLogged",
			modify: func(ob *models.ObligationFileDTO) {
				ob.Type = ptr("RIGHT")
				ob.Classification = ptr("RED")
			},
			expected: map[string][2]string{
				"Type":           {"RISK", "RIGHT"},
				"Classification": {"GREEN", "RED"},
			},
		},
		{
			name: "removingAllLicensesIsLogged",
			modify: func(ob *models.ObligationFileDTO) {
				ob.LicenseIds = &[]uuid.UUID{}
			},
			expected: map[string][2]string{
				"Licenses": {licenseId.String(), ""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			topic := "import-changelog-" + tt.name
			w := makeRequest("POST", "/obligations", models.ObligationCreateDTO{
				Topic:          topic,
				Type:           "RISK",
				Text:           "import changelog test",
				Classification: "GREEN",
				Comment:        ptr("import changelog test"),
				Active:         ptr(true),
				TextUpdatable:  ptr(false),
				Category:       "GENERAL",
				LicenseIds:     []uuid.UUID{licenseId},
			}, true)
			assert.Equal(t, http.StatusCreated, w.Code)
			var created models.ObligationResponse
			if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
				t.Fatalf("Error unmarshalling JSON: %v", err)
			}
			if len(created.Data) != 1 {
				t.Fatalf("expected 1 obligation, got %d", len(created.Data))
			}
			id := created.Data[0].Id
			auditsBefore := len(getAudits(t, id))

			ob := models.ObligationFileDTO{
				Id:             &id,
				Topic:          ptr(topic),
				Type:           ptr("RISK"),
				Text:           ptr("import changelog test"),
				Classification: ptr("GREEN"),
				Comment:        ptr("import changelog test"),
				Active:         ptr(true),
				TextUpdatable:  ptr(false),
				Category:       ptr("GENERAL"),
				LicenseIds:     &[]uuid.UUID{licenseId},
			}
			tt.modify(&ob)

			jsonData, err := json.Marshal([]models.ObligationFileDTO{ob})
			assert.NoError(t, err)
			body := &bytes.Buffer{}
			writer := multipart.NewWriter(body)
			part, err := writer.CreateFormFile("file", "obligations.json")
			assert.NoError(t, err)
			_, err = part.Write(jsonData)
			assert.NoError(t, err)
			assert.NoError(t, writer.Close())

			req := httptest.NewRequest("POST", baseURL+"/obligations/import", body)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			req.Header.Set("Authorization", "Bearer "+AuthToken)
			w = httptest.NewRecorder()
			api.Router().ServeHTTP(w, req)
			assert.Equal(t, http.StatusOK, w.Code)

			audits := getAudits(t, id)
			if len(tt.expected) == 0 {
				assert.Len(t, audits, auditsBefore)
				return
			}
			if len(audits) != auditsBefore+1 {
				t.Fatalf("expected 1 new audit, got %d", len(audits)-auditsBefore)
			}

			w = makeRequest("GET", "/audits/"+audits[0].Id.String()+"/changes", nil, true)
			assert.Equal(t, http.StatusOK, w.Code)
			var changes models.ChangeLogResponse
			if err := json.Unmarshal(w.Body.Bytes(), &changes); err != nil {
				t.Fatalf("Error unmarshalling JSON: %v", err)
			}
			actual := map[string][2]string{}
			for _, change := range changes.Data {
				actual[change.Field] = [2]string{*change.OldValue, *change.UpdatedValue}
			}
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestGetSimilarObligations(t *testing.T) {
	t.Run("findSimilarObligations", func(t *testing.T) {
		similarityReq := models.SimilarityRequest{
			Text: "You must include the copyright notice and this permission notice in all copies",
		}

		w := makeRequest("POST", "/obligations/similarity", similarityReq, true)
		assert.Equal(t, http.StatusOK, w.Code)

		var res models.ApiResponse[[]models.SimilarObligation]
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

		w := makeRequest("POST", "/obligations/similarity", similarityReq, true)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("findSimilarWithInvalidJSON", func(t *testing.T) {
		fullPath := baseURL + "/obligations/similarity"
		req := httptest.NewRequest("POST", fullPath, bytes.NewBuffer([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+AuthToken)
		w := httptest.NewRecorder()
		api.Router().ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
