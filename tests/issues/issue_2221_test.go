package issues

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ClickHouse/clickhouse-go/v2"
	clickhouse_tests "github.com/ClickHouse/clickhouse-go/v2/tests"
	clickhouse_std_tests "github.com/ClickHouse/clickhouse-go/v2/tests/std"
)

// Test2221 verifies that a driver.Valuer in a {name:Type} query parameter is sent as
// the result of Value(), not as the fmt.Sprint text of the Go value.
// See https://github.com/ClickHouse/clickhouse-go/issues/2221.
func Test2221(t *testing.T) {
	useSSL, err := strconv.ParseBool(clickhouse_tests.GetEnv("CLICKHOUSE_USE_SSL", "false"))
	require.NoError(t, err)

	tm := time.Unix(1700000000, 0).UTC()
	cases := []struct {
		name  string
		query string
		value any
		want  string
	}{
		{"string", "SELECT toString(tuple({p:Nullable(String)}))", sql.NullString{String: "alice", Valid: true}, "('alice')"},
		{"null string", "SELECT toString(tuple({p:Nullable(String)}))", sql.NullString{}, "(NULL)"},
		{"int", "SELECT toString(tuple({p:Nullable(Int64)}))", sql.NullInt64{Int64: 42, Valid: true}, "(42)"},
		{"null int", "SELECT toString(tuple({p:Nullable(Int64)}))", sql.NullInt64{}, "(NULL)"},
		{"time", "SELECT toString(tuple({p:Nullable(DateTime('UTC'))}))", sql.NullTime{Time: tm, Valid: true}, "('2023-11-14 22:13:20')"},
		{"array", "SELECT toString({p:Array(Nullable(String))})", []sql.NullString{{String: "x", Valid: true}, {}}, "['x',NULL]"},
		{"map", "SELECT toString({p:Map(String, Nullable(Int64))})", map[string]sql.NullInt64{"k": {Int64: 1, Valid: true}}, "{'k':1}"},
		{"client-side array", "SELECT toString(@p)", []sql.NullString{{String: "x", Valid: true}, {}}, "['x',NULL]"},
	}

	for _, protocol := range []clickhouse.Protocol{clickhouse.Native, clickhouse.HTTP} {
		t.Run(fmt.Sprintf("%v", protocol), func(t *testing.T) {
			ctx := context.Background()

			t.Run("native", func(t *testing.T) {
				conn, err := clickhouse_tests.GetConnection(testSet, t, protocol, nil, nil, nil)
				require.NoError(t, err)
				t.Cleanup(func() { conn.Close() })
				if !clickhouse_tests.CheckMinServerServerVersion(t, conn, 22, 8, 0) {
					t.Skip("server-side query parameters need ClickHouse 22.8 or later")
				}
				for _, tc := range cases {
					t.Run(tc.name, func(t *testing.T) {
						var got string
						require.NoError(t, conn.QueryRow(ctx, tc.query, clickhouse.Named("p", tc.value)).Scan(&got))
						assert.Equal(t, tc.want, got)
					})
				}
			})

			t.Run("std", func(t *testing.T) {
				db, err := clickhouse_std_tests.GetDSNConnection(testSet, protocol, useSSL, nil)
				require.NoError(t, err)
				t.Cleanup(func() { db.Close() })
				if !clickhouse_std_tests.CheckMinServerVersion(t, db, 22, 8, 0) {
					t.Skip("server-side query parameters need ClickHouse 22.8 or later")
				}
				for _, tc := range cases {
					t.Run(tc.name, func(t *testing.T) {
						var got string
						require.NoError(t, db.QueryRowContext(ctx, tc.query, sql.Named("p", tc.value)).Scan(&got))
						assert.Equal(t, tc.want, got)
					})
				}
			})
		})
	}
}
