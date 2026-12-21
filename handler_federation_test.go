package xedni_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ipni/xedni"
	"github.com/stretchr/testify/require"
)

func TestSampleHandlerFederationEpochAndHeaders(t *testing.T) {
	subject, err := xedni.New(
		xedni.WithStorePath(t.TempDir()),
		xedni.WithDelegateIndexer(noopStore{}),
	)
	require.NoError(t, err)
	mux := subject.ServeMux()

	t.Run("valid federation_epoch sets JSON headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/ipni/v0/sample/12D3KooWKTMKoNRJUwdGjuoY3FdtXzARas9UczGsPLw2MgPaLCnh/eW95bw%3D%3D?federation_epoch=42", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		res := rec.Result()
		defer res.Body.Close()

		require.Equal(t, http.StatusOK, res.StatusCode, "body: %s", rec.Body.String())
		require.Equal(t, "application/json; charset=utf-8", res.Header.Get("Content-Type"))
		require.Equal(t, "nosniff", res.Header.Get("X-Content-Type-Options"))
	})

	t.Run("invalid federation_epoch returns 400 with JSON headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/ipni/v0/sample/12D3KooWKTMKoNRJUwdGjuoY3FdtXzARas9UczGsPLw2MgPaLCnh/eW95bw%3D%3D?federation_epoch=notanumber", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		res := rec.Result()
		defer res.Body.Close()

		require.Equal(t, http.StatusBadRequest, res.StatusCode)
		require.True(t, strings.Contains(rec.Body.String(), `"error":"invalid federation epoch"`))
		require.Equal(t, "application/json; charset=utf-8", res.Header.Get("Content-Type"))
		require.Equal(t, "nosniff", res.Header.Get("X-Content-Type-Options"))
	})
}
