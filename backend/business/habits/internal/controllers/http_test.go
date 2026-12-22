package controllers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type sessionStub struct{}

func (sessionStub) Owner(context.Context, string) (int64, error) { return 1, nil }

func TestRejectBeforeWrite(t *testing.T) {
	api := API{Sessions: sessionStub{}}
	for _, tc := range []struct {
		path, body string
		auth       bool
		want       int
	}{
		{"/today", `{"zone":"UTC"}`, false, 401},
		{"/today", `{"zone":"UTC","accountId":7}`, true, 400},
		{"/record", `{"zone":"UTC","date":"2000-01-01","id":1,"total":5}`, true, 409},
		{"/archive", `{"zone":"UTC","date":"2099-01-01","id":1}`, true, 409},
		{"/target", `{"zone":"Bad/Zone","date":"2026-01-01","id":1,"target":1}`, true, 400},
	} {
		r := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
		if tc.auth {
			r.AddCookie(&http.Cookie{Name: "seven_session", Value: "test"})
		}
		w := httptest.NewRecorder()
		api.ServeHTTP(w, r)
		if w.Code != tc.want || w.Body.String() != "{}" {
			t.Fatal(tc.path, w.Code, w.Body.String())
		}
	}
}
