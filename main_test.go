package main

import (
	"bytes"
	"testing"
)

const expectedHelpText = `Possible usages:
- Run a query: glpi-agent query <sql>
`

func TestRun(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantOut string
		wantErr string
	}{
		{
			name:    "no args",
			args:    []string{"glpi-agent"},
			wantErr: "no command specified",
		},
		{
			name:    "help (short version)",
			args:    []string{"glpi-agent", "-h"},
			wantOut: expectedHelpText,
		},
		{
			name:    "help (long version)",
			args:    []string{"glpi-agent", "--help"},
			wantOut: expectedHelpText,
		},
		{
			name:    "unknown command",
			args:    []string{"glpi-agent", "not-a-command"},
			wantErr: "command not found: \"not-a-command\"",
		},
		{
			name:    "command with invalid parameters",
			args:    []string{"glpi-agent", "query", "select 1", "select 2"},
			wantErr: "expected 1 argument <sql>, got 2",
		},
		{
			name:    "command with valid parameters",
			args:    []string{"glpi-agent", "query", "select 1"},
			wantOut: "+---+\n| 1 |\n+---+\n| 1 |\n+---+\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			gotErr := run(t.Context(), tt.args, &out)

			if gotErr == nil {
				if tt.wantErr != "" {
					t.Errorf("run() returned nil, wanted %q", tt.wantErr)
				}
			} else {
				if gotErr.Error() != tt.wantErr {
					t.Errorf("run() returned %q, wanted %q", gotErr, tt.wantErr)
				}
			}

			if got := out.String(); got != tt.wantOut {
				t.Errorf("run() outputted %q, wanted %q", got, tt.wantOut)
			}
		})
	}
}
