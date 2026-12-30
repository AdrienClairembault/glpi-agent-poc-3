package command

import (
	"fmt"
	"io"
)

// Query is the command that runs a SQL query.
type Query struct {
	// SQL is the content of the query to run.
	SQL string
}

func (q *Query) Key() string {
	return "query"
}

func (q *Query) Description() string {
	return "Run a query"
}

func (q *Query) Usage() string {
	return "<sql>"
}

// ParseArgs sets the SQL query from args, which must contain exactly one element.
func (q *Query) ParseArgs(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("expected 1 argument <sql>, got %d", len(args))
	}

	q.SQL = args[0]
	return nil
}

// Execute runs the SQL query and writes the result to out.
func (q *Query) Execute(out io.Writer) error {
	fmt.Fprintf(out, "Executing query: %s\n", q.SQL)
	// TODO: execute the query and output the result (not done yet).
	return nil
}
