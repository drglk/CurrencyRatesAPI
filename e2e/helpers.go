//go:build e2e
// +build e2e

package e2e

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	migrationsfs "currencyapi/tools/migrator/migrations"

	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func startPostgres(t T) (dsn string, terminate func()) {
	t.Helper()
	ctx := context.Background()

	req := tc.ContainerRequest{
		Image:        "postgres:17-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "test",
			"POSTGRES_PASSWORD": "test",
			"POSTGRES_DB":       "currency",
		},
		WaitingFor: wait.ForAll(
			wait.ForLog("database system is ready to accept connections"),
			wait.ForListeningPort("5432/tcp"),
		).WithDeadline(2 * time.Minute),
	}

	c, err := tc.GenericContainer(ctx, tc.GenericContainerRequest{ContainerRequest: req, Started: true})
	if err != nil {
		t.Fatalf("pg start: %v", err)
	}

	host, _ := c.Host(ctx)
	port, _ := c.MappedPort(ctx, "5432/tcp")
	dsn = fmt.Sprintf("postgres://test:test@%s:%s/currency?sslmode=disable", host, port.Port())

	return dsn, func() { _ = c.Terminate(ctx) }
}

func waitDBReady(t T, dsn string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)

	for {
		db, err := sql.Open("postgres", dsn)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
			pingErr := db.PingContext(ctx)
			cancel()
			_ = db.Close()
			if pingErr == nil {
				return // готово
			}
			err = pingErr
		}
		if time.Now().After(deadline) {
			t.Fatalf("db not ready: %v", err)
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func applyMigrations(t T, dsn string) {
	t.Helper()

	src, err := iofs.New(migrationsfs.FS, ".")
	if err != nil {
		t.Fatalf("iofs src: %v", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}

	if err := m.Up(); err != nil && err.Error() != "no change" {
		t.Fatalf("migrate up: %v", err)
	}
}
func openDB(t T, dsn string) *sqlx.DB {
	t.Helper()
	db, err := sqlx.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping db: %v", err)
	}
	return db
}

func startCBRMock(t T, xmlBody []byte, gzipOn bool, status int) (url string, close func()) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("date_req") == "" {
			http.Error(w, "missing date_req", http.StatusBadRequest)
			return
		}
		w.WriteHeader(status)
		if gzipOn {
			w.Header().Set("Content-Encoding", "gzip")
			var gz bytes.Buffer
			gzw := gzip.NewWriter(&gz)
			_, _ = gzw.Write(xmlBody)
			_ = gzw.Close()
			_, _ = w.Write(gz.Bytes())
			return
		}
		_, _ = w.Write(xmlBody)
	}))
	return srv.URL, srv.Close
}

func startHTTP(t T, h http.Handler) (baseURL string, stop func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv := &http.Server{Handler: h}
	go func() { _ = srv.Serve(ln) }()
	return "http://" + ln.Addr().String(), func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
}

type T interface {
	Helper()
	Fatalf(format string, args ...any)
}
