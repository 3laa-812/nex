//go:build integration

package http

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccountExportAsyncIntegration(t *testing.T) {
	ts, _, _ := newTestServer(t)
	client := ts.Client()

	resp, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "email:export-me@example.com:Export Me",
	}, "", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var tp struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(body, &tp))

	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/me/exports", nil, tp.AccessToken, nil)
	require.Equal(t, http.StatusAccepted, resp.StatusCode)
	var st struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	require.NoError(t, json.Unmarshal(body, &st))
	require.NotEmpty(t, st.ID)

	resp, body = doJSON(t, client, "GET", ts.URL+"/v1/me/exports/"+st.ID, nil, tp.AccessToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var status struct {
		Status      string  `json:"status"`
		DownloadURL *string `json:"downloadUrl"`
	}
	require.NoError(t, json.Unmarshal(body, &status))
	require.Equal(t, "ready", status.Status)
	require.NotNil(t, status.DownloadURL)

	resp, body = doJSON(t, client, "GET", ts.URL+*status.DownloadURL, nil, tp.AccessToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var exported map[string]any
	require.NoError(t, json.Unmarshal(body, &exported))
	require.Contains(t, exported, "categories")
}
