//go:build integration

package http

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccountExportCrossUserAccessIntegration(t *testing.T) {
	ts, _, _ := newTestServer(t)
	client := ts.Client()

	// User A creates an export.
	resp, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "email:usera@example.com:User A",
	}, "", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var tpA struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(body, &tpA))

	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/me/exports", nil, tpA.AccessToken, nil)
	require.Equal(t, http.StatusAccepted, resp.StatusCode)
	var st struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(body, &st))

	// User B tries to read and download user A's export.
	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "email:userb@example.com:User B",
	}, "", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var tpB struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(body, &tpB))

	resp, _ = doJSON(t, client, "GET", ts.URL+"/v1/me/exports/"+st.ID, nil, tpB.AccessToken, nil)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)

	resp, _ = doJSON(t, client, "GET", ts.URL+"/v1/me/exports/"+st.ID+"/download", nil, tpB.AccessToken, nil)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
}
