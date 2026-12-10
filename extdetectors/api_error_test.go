// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package extdetectors

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
)

func TestApiErrorKeepsTheResponseBodyOutOfTheTitle(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"bad id"}`))
	}))
	defer ts.Close()
	res, err := resty.New().R().Get(ts.URL)
	assert.NoError(t, err)

	apiErr := apiError("Splunk API responded with unexpected status code 400", res, nil)

	assert.Equal(t, "Splunk API responded with unexpected status code 400", apiErr.Title)
	assert.Equal(t, `Response: {"message":"bad id"}`, *apiErr.Detail)
}
