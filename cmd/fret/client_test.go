package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAddOutput(t *testing.T) {
	for _, tt := range []struct {
		name, response, want string
	}{
		{
			"single duplicate",
			`{"files":[{"number":"FR-0012","name":"a.iso","status":"duplicate","error":"Already at the dock as FR-0007"}]}`,
			"Shipment \"Shipment of 1 parcel\": 1 parcel\n  FR-0012  a.iso  (already at the dock as FR-0007)\n",
		},
		{
			"multiple parcels",
			`{"files":[{"number":"FR-0012","name":"a.iso"},{"number":"FR-0013","name":"b.iso"}]}`,
			"Shipment \"Shipment of 2 parcels\": 2 parcels\n  FR-0012  a.iso  (at the dock)\n  FR-0013  b.iso  (at the dock)\n",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, tt.response)
			}))
			defer srv.Close()
			t.Setenv("FRET_URL", srv.URL)
			t.Setenv("FRET_TOKEN", "")
			var out, stderr bytes.Buffer
			if code := cmdAdd([]string{"https://example.com/a.iso"}, strings.NewReader(""), &out, &stderr); code != 0 {
				t.Fatalf("add exited %d: %s", code, stderr.String())
			}
			if out.String() != tt.want {
				t.Errorf("got %q, want %q", out.String(), tt.want)
			}
		})
	}
}
