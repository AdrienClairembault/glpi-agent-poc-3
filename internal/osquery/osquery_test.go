package osquery

import (
	"testing"
	"time"
)

func TestRunQuery(t *testing.T) {
	client := NewClient()

	// Special client to test a missing binary
	invalidBinaryClient := NewClient()
	invalidBinaryClient.BinPath = "not-a-real-binary"

	// Special client to test an invalid path to the binary
	invalidBinaryPathClient := NewClient()
	invalidBinaryPathClient.BinPath = "/not/a/real/path/osqueri"

	shortTimeoutClient := NewClient()
	shortTimeoutClient.Timeout = 50 * time.Millisecond

	tests := []struct {
		name    string
		client  *Client
		query   string
		want    string
		wantErr string
	}{
		{
			name:    "invalid binary",
			client:  invalidBinaryClient,
			query:   "SELECT 1",
			wantErr: "osqueryi binary not found: \"not-a-real-binary\"",
		},
		{
			name:    "invalid binary path",
			client:  invalidBinaryPathClient,
			query:   "SELECT 1",
			wantErr: "osqueryi binary not found: \"/not/a/real/path/osqueri\"",
		},
		{
			name:    "timeout",
			client:  shortTimeoutClient,
			query:   "SELECT 1",
			wantErr: "timeout exceeded",
		},
		{
			name:   "simple query",
			client: client,
			query:  "SELECT 1",
			want:   "+---+\n| 1 |\n+---+\n| 1 |\n+---+\n",
		},
		{
			name:    "invalid query",
			client:  client,
			query:   "aaaa",
			wantErr: "query failed: Error: near \"aaaa\": syntax error",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := tt.client.Run(t.Context(), tt.query)

			if gotErr == nil {
				if tt.wantErr != "" {
					t.Errorf("Run() did not error, wanted %q", tt.wantErr)
				}
			} else {
				if gotErr.Error() != tt.wantErr {
					t.Errorf("Run() errored with %q, wanted %q", gotErr, tt.wantErr)
				}
			}

			if got != tt.want {
				t.Errorf("Run() returned %q, wanted %q", got, tt.want)
			}
		})
	}
}
