package growthbook

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.klarlabs.de/rollops/pkg/plugin"
)

func TestReviewedPublicationWire(t *testing.T) {
	live := strings.Repeat("a", 64)
	landed := strings.Repeat("b", 64)
	key := "sha256:" + strings.Repeat("c", 64)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/growthbook/api/v2/features/checkout/reviewed-publication/production" || r.Header.Get("Authorization") != "Bearer fixture" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Method {
		case http.MethodGet:
			_, _ = fmt.Fprintf(w, `{"revision":%q,"enabled":false,"percentage":0}`, live)
		case http.MethodPost:
			var body struct {
				ExpectedRevision string `json:"expectedRevision"`
				RequestKey       string `json:"requestKey"`
				Enabled          bool   `json:"enabled"`
				Percentage       int    `json:"percentage"`
			}
			decoder := json.NewDecoder(r.Body)
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&body); err != nil || body.ExpectedRevision != live || body.RequestKey != key || !body.Enabled || body.Percentage != 40 {
				t.Errorf("unexpected POST body %+v (%v)", body, err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = fmt.Fprintf(w, `{"revision":%q,"enabled":true,"percentage":40,"version":2}`, landed)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(server.Close)

	p := Provider{BaseURL: server.URL + "/growthbook", Token: "fixture", HTTP: server.Client()}
	ref := plugin.FlagRef{Flag: "checkout", Environment: "production"}
	before, err := p.InspectFlag(t.Context(), ref)
	if err != nil || before.Revision != "sha256:"+live || !before.Value.Disabled {
		t.Fatalf("inspect got %+v, %v", before, err)
	}
	desired := plugin.FlagValue{Percentage: 40}
	result, err := p.ApplyReviewedFlag(t.Context(), plugin.FlagUpdate{
		Ref: ref, ExpectedRevision: before.Revision, Key: key, Desired: desired,
	})
	if err != nil || result.Snapshot == nil || result.Snapshot.Revision != "sha256:"+landed || result.Snapshot.Value != desired {
		t.Fatalf("publication got %+v, %v", result, err)
	}
}

func TestReviewedPublicationRejection(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusInternalServerError} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "provider secret", status)
			}))
			t.Cleanup(server.Close)
			p := Provider{BaseURL: server.URL, Token: "fixture", HTTP: server.Client()}
			result, err := p.ApplyReviewedFlag(t.Context(), plugin.FlagUpdate{
				Ref:              plugin.FlagRef{Flag: "checkout", Environment: "production"},
				ExpectedRevision: "sha256:" + strings.Repeat("a", 64),
				Key:              "sha256:" + strings.Repeat("b", 64),
			})
			if status == http.StatusConflict {
				if err != nil || !result.Conflict || result.Snapshot != nil {
					t.Fatalf("expected a conditional conflict, got %+v, %v", result, err)
				}
			} else if err == nil || strings.Contains(err.Error(), "provider secret") || result.Snapshot != nil || result.Conflict {
				t.Fatalf("expected a sanitized operation error, got %+v, %v", result, err)
			}
		})
	}
}
