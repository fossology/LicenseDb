// SPDX-License-Identifier: GPL-2.0-only

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fossology/LicenseDb/pkg/models"
	"github.com/fossology/LicenseDb/pkg/utils"
	"github.com/gin-gonic/gin"
)

func TestPaginationDefaultsForNonPositiveValues(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		query string
		page  int64
		limit int64
	}{
		{"?page=-2&limit=-5", utils.DefaultPage, utils.DefaultLimit},
		{"?page=0&limit=0", utils.DefaultPage, utils.DefaultLimit},
		{"?page=3&limit=7", 3, 7},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			router := gin.New()
			router.Use(PaginationMiddleware())
			router.GET("/", func(c *gin.Context) {
				value, _ := c.Get("page")
				page := value.(models.PaginationInput)
				if page.Page != tt.page || page.Limit != tt.limit {
					t.Errorf("got page %+v, want page %d limit %d", page, tt.page, tt.limit)
				}
				c.Status(http.StatusOK)
			})
			router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/"+tt.query, nil))
		})
	}
}
