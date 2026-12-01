//go:build wasip1 && !nofastlyhostcalls

package main

import (
	"context"
	"testing"

	"github.com/fastly/compute-sdk-go/fsthttp"
)

func TestReasonPhrase(t *testing.T) {
	for _, tc := range []struct {
		path, want string
	}{
		{"/custom", "Alright"},
		{"/empty", ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req, err := fsthttp.NewRequest("GET", "http://127.0.0.1:23457"+tc.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			req.CacheOptions.Pass = true

			resp, err := req.Send(context.Background(), "origin")
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			got, err := resp.ReasonPhrase()
			if err != nil {
				t.Fatalf("ReasonPhrase: %v", err)
			}
			if got != tc.want {
				t.Errorf("ReasonPhrase = %q, want %q", got, tc.want)
			}
		})
	}
}
