package clearbit_test

import (
	"errors"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-clearbit"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{clearbit.New()}}, laraveltest.Env(map[string]string{
		"CLEARBIT_API_KEY": "sk_test",
	}))
	return client, httpclienttest.New(client)
}

func TestCallsEachHost(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"name": "Acme"}))
	ctx := client.Context()
	c := clearbit.From(ctx)
	company, err := c.Company(ctx, "acme.com")
	if err != nil || company["name"] != "Acme" {
		t.Fatalf("company = %v %v", company, err)
	}
	if _, err := c.Reveal(ctx, "1.2.3.4"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Prospector(ctx, "acme.com", clearbit.ProspectorSearch{Role: "engineering"}); err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	want := []string{
		"https://company-stream.clearbit.com/v2/companies/find?domain=acme.com",
		"https://reveal.clearbit.com/v1/companies/find?ip=1.2.3.4",
		"https://prospector.clearbit.com/v1/people/search?domain=acme.com&role=engineering",
	}
	for i, u := range want {
		if sent[i].URL != u {
			t.Errorf("sent[%d] = %s, want %s", i, sent[i].URL, u)
		}
	}
	if got := sent[0].Header.Get("Authorization"); got != "Basic c2tfdGVzdDo=" {
		t.Errorf("auth = %q", got)
	}
}

func TestErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"error": map[string]any{"type": "unknown_record", "message": "Unknown email address"}}).WithStatus(404))
	ctx := client.Context()
	c := clearbit.From(ctx)
	var arg *clearbit.ArgumentError
	if _, err := c.Person(ctx, ""); !errors.As(err, &arg) {
		t.Errorf("empty = %v", err)
	}
	var apiErr *clearbit.APIError
	if _, err := c.Person(ctx, "x@y.z"); !errors.As(err, &apiErr) || apiErr.Status != 404 || apiErr.Message != "Unknown email address" {
		t.Errorf("person = %v", err)
	}
}
