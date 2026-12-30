package command

import (
	"bytes"
	"testing"
)

func TestQuery_ParseArgs(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantErr   string
		wantState Query
	}{
		{
			name:    "No args",
			args:    []string{},
			wantErr: "expected 1 argument <sql>, got 0",
		},
		{
			name:    "More than one args",
			args:    []string{"SELECT 1", "SELECT 2"},
			wantErr: "expected 1 argument <sql>, got 2",
		},
		{
			name:      "Valid args",
			args:      []string{"SELECT 1"},
			wantState: Query{SQL: "SELECT 1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := Query{}
			gotErr := query.ParseArgs(tt.args)

			// If we have an error
			if gotErr != nil {
				if gotErr.Error() != tt.wantErr {
					t.Errorf("ParseArgs() returned %q, wanted %q", gotErr, tt.wantErr)
				}

				// Do not compare state on error as it isn't meant to be used.
				return
			}

			if tt.wantErr != "" {
				t.Errorf("ParseArgs() returned nil, wanted %q", tt.wantErr)
				return
			}

			if query != tt.wantState {
				t.Errorf("ParseArgs() set %+v, wanted %+v", query, tt.wantState)
			}
		})
	}
}

func TestQuery_Execute(t *testing.T) {
	tests := []struct {
		name    string
		query   Query
		wantOut string
		wantErr string
	}{
		{
			name:    "Execute a query",
			query:   Query{SQL: "SELECT 1"},
			wantOut: "+---+\n| 1 |\n+---+\n| 1 |\n+---+\n",
			wantErr: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			gotErr := tt.query.Execute(t.Context(), &out)

			if gotErr == nil {
				if tt.wantErr != "" {
					t.Errorf("Execute() returned nil, wanted %q", tt.wantErr)
				}
			} else {
				if gotErr.Error() != tt.wantErr {
					t.Errorf("Execute() returned %q, wanted %q", gotErr, tt.wantErr)
				}
			}

			if got := out.String(); got != tt.wantOut {
				t.Errorf("Execute() outputted %q, wanted %q", got, tt.wantOut)
			}
		})
	}
}
