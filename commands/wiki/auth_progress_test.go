package wiki

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOrdinaryOAuthAPIProgressIsQuietAndHonorsCancellation(t *testing.T) {
	isolateWikiProfiles(t)
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		fmt.Fprint(w, `{"query":{"userinfo":{"id":1,"name":"Fixture"}}}`)
	}))
	defer server.Close()
	seedAPIOAuth(t, server.URL+"/w/api.php")
	for _, test := range []struct{ anon, canceled bool }{{false, false}, {false, true}, {true, false}} {
		cmd := NewWikiCmd()
		var stdout, stderr bytes.Buffer
		cmd.SetOut(&stdout)
		cmd.SetErr(&stderr)
		args := []string{"api", "query", "-f", "meta=userinfo"}
		if test.anon {
			args = append(args, "--anon")
		}
		cmd.SetArgs(args)
		ctx, cancel := context.WithCancel(context.Background())
		if test.canceled {
			cancel()
		}
		cmd.SetContext(ctx)
		err := cmd.Execute()
		cancel()
		if test.canceled {
			if !errors.Is(err, context.Canceled) || stdout.Len() != 0 {
				t.Fatal(stdout.String(), err)
			}
		} else if err != nil || !json.Valid(stdout.Bytes()) {
			t.Fatal(stdout.String(), err)
		}
		if !test.canceled && stderr.Len() != 0 || test.canceled && strings.TrimSpace(stderr.String()) != "Error: context canceled" {
			t.Fatal("unexpected stderr", stderr.String())
		}
	}
	if requests != 2 {
		t.Fatal(requests)
	}
}

func TestOAuthPageDiffKeepsRoutineCredentialReadsQuiet(t *testing.T) {
	isolateWikiProfiles(t)
	const revision = "2461845393"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			t.Error("expected saved OAuth authentication")
		}
		if r.URL.Query().Get("action") == "compare" {
			fmt.Fprint(w, `{"compare":{"fromrevid":2461845392,"torevid":2461845393,"body":"<tr><td><pre>@@ -1 +1 @@\n-old\n+new\n</pre></td></tr>"}}`)
			return
		}
		fmt.Fprint(w, `{"query":{"pages":[{"title":"Earth","revisions":[{"revid":2461845393,"parentid":2461845392}]}]}}`)
	}))
	defer server.Close()
	endpoint := server.URL + "/w/api.php"
	seedAPIOAuth(t, endpoint)
	cmd := NewWikiCmd()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"page", "diff", revision, "--wiki", endpoint})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "-old\n+new") || stderr.Len() != 0 {
		t.Fatalf("stdout = %q; stderr = %q", stdout.String(), stderr.String())
	}
}
