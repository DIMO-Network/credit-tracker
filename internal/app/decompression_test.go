package app

import (
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DIMO-Network/credit-tracker/internal/config"
	"github.com/DIMO-Network/credit-tracker/internal/controllers/httphandlers"
	"github.com/DIMO-Network/server-garage/pkg/fibercommon"
	"github.com/stretchr/testify/require"
)

func TestHTTPServerBoundsDecompressedBody(t *testing.T) {
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"keys":[]}`))
	}))
	defer jwks.Close()

	app := setupHttpServer(context.Background(), &config.Settings{JWKKeySetURL: jwks.URL}, &httphandlers.HTTPController{})

	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, err := zw.Write(make([]byte, fibercommon.DefaultMaxDecompressedBodyBytes+1))
	require.NoError(t, err)
	require.NoError(t, zw.Close())

	req := httptest.NewRequest(http.MethodPost, "/v1/credits/1/usage", &buf)
	req.Header.Set("Content-Encoding", "gzip")

	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	defer resp.Body.Close() //nolint:errcheck
	require.Equal(t, http.StatusRequestEntityTooLarge, resp.StatusCode)
}
