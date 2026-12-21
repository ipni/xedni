package xedni

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multihash"
)

type captureSampler struct {
	got Population
}

func (c *captureSampler) Sample(_ context.Context, pop Population) ([]multihash.Multihash, error) {
	c.got = pop
	return nil, nil
}

func TestSampleHandlerFederationEpochAndHeaders(t *testing.T) {
	cs := &captureSampler{}
	x := &Xedni{store: cs}

	pid, err := peer.Decode("12D3KooWKRyzVWW6ChFjQjK4miCty85Niy48tpPV95XdKu1BcvMA")
	if err != nil {
		t.Fatal(err)
	}
	ctxID := base64.StdEncoding.EncodeToString([]byte("ctx"))
	req := httptest.NewRequest(http.MethodGet, "/ipni/v0/sample/"+pid.String()+"/"+ctxID+"?federation_epoch=42", nil)
	rec := httptest.NewRecorder()

	x.ServeMux().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for valid federation_epoch=42, got %d: %s", rec.Code, rec.Body.String())
	}
	if cs.got.FederationEpoch != 42 {
		t.Fatalf("expected FederationEpoch=42, got %d", cs.got.FederationEpoch)
	}
	if ct := rec.Result().Header.Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("expected Content-Type application/json; charset=utf-8, got %q", ct)
	}
	if nosniff := rec.Result().Header.Get("X-Content-Type-Options"); nosniff != "nosniff" {
		t.Fatalf("expected X-Content-Type-Options nosniff, got %q", nosniff)
	}
}
