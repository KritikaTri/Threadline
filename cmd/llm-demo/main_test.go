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
		{"complete", "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\" world\"}]},\"finishReason\":\"STOP\"}]}\n\n", false},
		{"partial failure", "data: garbage\n\n", true},
	} {
		test.Run(scenario.name, func(test *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				writer.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprint(writer, "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"Hello\"}]}}]}\n\n")
				writer.(http.Flusher).Flush()
				fmt.Fprint(writer, scenario.ending)
			}))
			defer server.Close()
			test.Setenv("LLM_PROVIDER", "gemini")
			test.Setenv("GEMINI_API_KEY", "test-key")
			test.Setenv("GEMINI_MODEL", "test-model")
			test.Setenv("GEMINI_BASE_URL", server.URL)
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
