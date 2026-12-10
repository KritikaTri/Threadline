package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDemoStreamingOutput(test *testing.T) {
	for _, scenario := range []struct {
		name    string
		ending  string
		wantErr bool
	}{
		{"complete", `{"message":{"content":" world"},"done":true}`, false},
		{"partial failure", `{"error":"model failed"}`, true},
	} {
		test.Run(scenario.name, func(test *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				fmt.Fprintln(writer, `{"message":{"content":"Hello"}}`)
				writer.(http.Flusher).Flush()
				fmt.Fprintln(writer, scenario.ending)
			}))
			defer server.Close()
			test.Setenv("LLM_PROVIDER", "ollama")
			test.Setenv("OLLAMA_MODEL", "test-model")
			test.Setenv("OLLAMA_BASE_URL", server.URL)
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			var output bytes.Buffer
			err := run(ctx, &output, "Hello")
			if (err != nil) != scenario.wantErr {
				test.Fatalf("run() error = %v; want error = %v", err, scenario.wantErr)
			}
			want := "Hello world\n"
			if scenario.wantErr {
				want = "Hello\n"
			}
			if output.String() != want {
				test.Fatalf("output = %q; want %q", output.String(), want)
			}
		})
	}
}
