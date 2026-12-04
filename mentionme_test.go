package mentionme_test

import (
	"encoding/json"
	"errors"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	mentionme "github.com/jeffersongoncalves/laravel-go-mention-me"
)

func newApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{mentionme.New()}},
		laraveltest.Env(map[string]string{"MENTIONME_API_KEY": "secret"}))
}

func TestSendsTokenAndFiltersEmptyFields(t *testing.T) {
	client := newApp(t)
	fake := httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{"ok": true}))
	mm := mentionme.From(client.Context())

	if _, err := mm.RedeemReward(client.Context(), "cust 1", "", "ORD-42"); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		var body map[string]any
		_ = json.Unmarshal(req.Body, &body)
		return req.URL == "https://api.mention-me.com/api/v2/referrer/cust%201/rewards/redeem" && req.Method == "POST" &&
			req.HasHeader("Authorization", "Bearer secret") &&
			len(body) == 1 && body["order_number"] == "ORD-42"
	})

	got, err := mm.GetShareLinks(client.Context(), "cust-1")
	if err != nil || got.(map[string]any)["ok"] != true {
		t.Fatalf("got %v, %v", got, err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://api.mention-me.com/api/v2/referrer/cust-1/share-links" && req.Method == "GET"
	})
}

func TestErrorsUseMessageThenBody(t *testing.T) {
	client := newApp(t)
	httpclienttest.New(client).
		Respond("*/referral/*", httpclienttest.JSON(map[string]any{"message": "Referral not found"}).WithStatus(404)).
		Respond("*/referee", httpclienttest.Text("upstream down").WithStatus(502))
	mm := mentionme.From(client.Context())

	var apiErr *mentionme.APIError
	_, err := mm.GetReferral(client.Context(), "r1")
	if !errors.As(err, &apiErr) || apiErr.Status != 404 || apiErr.Message != "Referral not found" {
		t.Errorf("err = %v", err)
	}
	_, err = mm.CreateReferee(client.Context(), mentionme.Object{"customer": mentionme.Object{"emailAddress": "bob@acme.com"}})
	if !errors.As(err, &apiErr) || apiErr.Status != 502 || apiErr.Message != "upstream down" {
		t.Errorf("err = %v", err)
	}
}
