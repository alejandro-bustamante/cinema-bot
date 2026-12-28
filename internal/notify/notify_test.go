package notify

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendPublishesToTopic(t *testing.T) {
	var gotPath, gotTitle, gotAuth, gotBody, gotClick, gotPriority string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotTitle = r.Header.Get("Title")
		gotAuth = r.Header.Get("Authorization")
		gotClick = r.Header.Get("Click")
		gotPriority = r.Header.Get("Priority")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	n := &Ntfy{Server: srv.URL + "/", Topic: "cinema", Token: "tok", HTTP: srv.Client()}
	if err := n.Send(context.Background(), "Tickets on sale", "3 showtimes", "https://example.test/ecommerce/"); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if gotPath != "/cinema" {
		t.Errorf("path = %s", gotPath)
	}
	if gotTitle != "Tickets on sale" {
		t.Errorf("title = %s", gotTitle)
	}
	if gotAuth != "Bearer tok" {
		t.Errorf("auth = %s", gotAuth)
	}
	if gotBody != "3 showtimes" {
		t.Errorf("body = %s", gotBody)
	}
	if gotClick != "https://example.test/ecommerce/" {
		t.Errorf("click = %s", gotClick)
	}
	if gotPriority != "high" {
		t.Errorf("priority = %s", gotPriority)
	}
}

func TestSendReportsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no", http.StatusUnauthorized)
	}))
	defer srv.Close()

	n := &Ntfy{Server: srv.URL, Topic: "cinema", HTTP: srv.Client()}
	err := n.Send(context.Background(), "t", "m", "")
	if err == nil {
		t.Fatal("expected an error")
	}
}
