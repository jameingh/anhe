package engine

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCompareSemver(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v0.2.0", "0.1.0", 1},
		{"0.1.0", "v0.1.0", 0},
		{"v0.1.0", "0.1.1", -1},
		{"v1.0.0-beta.1", "v0.9.9", 1},
	}
	for _, tc := range cases {
		if got := compareSemver(tc.a, tc.b); got != tc.want {
			t.Fatalf("compareSemver(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestCheckForUpdate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v0.2.0","html_url":"https://github.com/jameingh/anhe/releases/tag/v0.2.0"}`))
	}))
	defer srv.Close()

	has, tag, url, err := CheckForUpdate(srv.URL, "0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if !has || tag != "v0.2.0" || url == "" {
		t.Fatalf("unexpected update result: has=%v tag=%q url=%q", has, tag, url)
	}

	has, _, _, err = CheckForUpdate(srv.URL, "0.2.0")
	if err != nil || has {
		t.Fatalf("expected no update for same version, got has=%v err=%v", has, err)
	}
}
