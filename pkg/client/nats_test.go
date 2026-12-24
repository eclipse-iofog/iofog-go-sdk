package client

import (
	"errors"
	"net/http"
	"reflect"
	"testing"
)

func TestRemoveNatsHubPeers(t *testing.T) {
	clt := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v3/nats/hub/peers/remove" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if auth := r.Header.Get("Authorization"); auth != "Bearer test-token" {
			t.Errorf("authorization = %q", auth)
		}
		want := map[string]any{"servers": []any{"nats-3", "nats-4"}}
		if got := readJSONObject(t, r); !reflect.DeepEqual(got, want) {
			t.Errorf("body = %v, want %v", got, want)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"removed":["nats-3"],"notMembers":["nats-4"]}`))
	})

	resp, err := clt.RemoveNatsHubPeers(&NatsHubPeersRemoveRequest{Servers: []string{"nats-3", "nats-4"}})
	if err != nil {
		t.Fatalf("RemoveNatsHubPeers: %v", err)
	}
	want := NatsHubPeersRemoveResponse{Removed: []string{"nats-3"}, NotMembers: []string{"nats-4"}}
	if !reflect.DeepEqual(resp, want) {
		t.Fatalf("response = %+v, want %+v", resp, want)
	}
}

func TestRemoveNatsHubPeersErrorCodes(t *testing.T) {
	codes := []int{
		http.StatusBadRequest,
		http.StatusForbidden,
		http.StatusConflict,
		http.StatusServiceUnavailable,
	}
	for _, code := range codes {
		t.Run(http.StatusText(code), func(t *testing.T) {
			calls := 0
			clt := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
				calls++
				w.WriteHeader(code)
			})
			_, err := clt.RemoveNatsHubPeers(&NatsHubPeersRemoveRequest{Servers: []string{"nats-3"}})
			requireHTTPErrorCode(t, err, code)
			if calls != 1 {
				t.Fatalf("calls = %d, want 1", calls)
			}
		})
	}
}

func TestRemoveNatsHubPeersUnsupportedController(t *testing.T) {
	clt := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	_, err := clt.RemoveNatsHubPeers(&NatsHubPeersRemoveRequest{Servers: []string{"nats-3"}})
	var notFound *NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("expected *NotFoundError, got %T: %v", err, err)
	}
}

func TestGetNatsBootstrapJwtBundle(t *testing.T) {
	const base = `"operatorJwt":"op-jwt","operatorPublicKey":"OPUB","operatorSeed":"op-seed",` +
		`"systemAccountJwt":"sys-jwt","systemAccountPublicKey":"ASYS","sysUserCredsBase64":"Y3JlZHM="`
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{
			name: "bundle",
			body: `{` + base + `,"jwtBundle":{"ASYS.jwt":"sys-jwt","AAPP.jwt":"app-jwt","AOLD.delete-claim":"claim"}}`,
			want: map[string]string{"ASYS.jwt": "sys-jwt", "AAPP.jwt": "app-jwt", "AOLD.delete-claim": "claim"},
		},
		{name: "older Controller", body: `{` + base + `}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clt := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/v3/nats/bootstrap" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.body))
			})
			got, err := clt.GetNatsBootstrap()
			if err != nil {
				t.Fatalf("GetNatsBootstrap: %v", err)
			}
			want := NatsBootstrapResponse{
				OperatorJwt:            "op-jwt",
				OperatorPublicKey:      "OPUB",
				OperatorSeed:           "op-seed",
				SystemAccountJwt:       "sys-jwt",
				SystemAccountPublicKey: "ASYS",
				SysUserCredsBase64:     "Y3JlZHM=",
				JwtBundle:              tt.want,
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("response = %+v, want %+v", got, want)
			}
		})
	}
}
