//go:build integration

package http

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccountDeletionRequestIntegration(t *testing.T) {
	ts, _, _ := newTestServer(t)
	client := ts.Client()

	resp, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "email:delete-me@example.com:Delete Me",
	}, "", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var tp struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(body, &tp))

	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/me/deletion", nil, tp.AccessToken, nil)
	require.Equal(t, http.StatusAccepted, resp.StatusCode)

	var state struct {
		Status     string `json:"status"`
		PurgeAfter string `json:"purgeAfter"`
	}
	require.NoError(t, json.Unmarshal(body, &state))
	require.Equal(t, "scheduled", state.Status)
	require.NotEmpty(t, state.PurgeAfter)

	resp, body = doJSON(t, client, "GET", ts.URL+"/v1/me/export", nil, tp.AccessToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var exported map[string]any
	require.NoError(t, json.Unmarshal(body, &exported))
	require.Contains(t, exported, "categories")
}
