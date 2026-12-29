package command

import (
	"fmt"
	"io"
)

// Query is the command that runs a SQL query.
type Query struct{}

// QueryParameters contains the parameters of [Query.Execute].
type QueryParameters struct {
	// SQL is the content of the query to run.
	SQL string
}

func (q Query) Key() string {
	return "query"
}

func (q Query) Description() string {
	return "Run a query"
}

func (q Query) Usage() string {
	return "<sql>"
}

func (q Query) ExecuteCLI(args []string, out io.Writer) error {
	params, err := parseQueryParameters(args)
	if err != nil {
		return err
	}

	return q.Execute(params, out)
}

// Execute runs the query described by params.
func (q Query) Execute(params QueryParameters, out io.Writer) error {
	fmt.Fprintf(out, "Executing query: %s\n", params.SQL)
	return nil
}

// parseQueryParameters converts command-line arguments to QueryParameters.
func parseQueryParameters(args []string) (QueryParameters, error) {
	if len(args) != 1 {
		return QueryParameters{}, fmt.Errorf("expected 1 argument <sql>, got %d", len(args))
	}

	return QueryParameters{SQL: args[0]}, nil
}
