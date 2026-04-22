package simple_connection

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// "postgres://YouUserName:YouPassword@YouHostName:5432/YourDatabaseName"
func CreateConnection(ctx context.Context) (*pgx.Conn, error) {

	return pgx.Connect(ctx, "postgres://postgres:postgres@localhost:5432/postgres")

}
