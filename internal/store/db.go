package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/pressly/goose/v3"
	"task-app/db"
	"task-app/internal/platform"
	"task-app/internal/store/sqlcdb"

	_ "modernc.org/sqlite"
)

type Store struct {
	WriterDB *sql.DB
	ReaderDB *sql.DB
	WriteQ   *sqlcdb.Queries
	ReadQ    *sqlcdb.Queries
	dbPath   string
}

func dsn(dbPath string, readOnly bool) string {
	q := url.Values{}
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "foreign_keys(ON)")
	if readOnly {
		q.Add("mode", "ro")
	} else {
		q.Add("_pragma", "journal_mode(WAL)")
		q.Add("_pragma", "synchronous(NORMAL)")
		q.Add("_txlock", "immediate")
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(dbPath), RawQuery: q.Encode()}
	return u.String()
}

func Open(dbPath string) (*Store, error) {
	writer, err := sql.Open("sqlite", dsn(dbPath, false))
	if err != nil {
		return nil, err
	}
	writer.SetMaxOpenConns(1)
	writer.SetMaxIdleConns(1)
	if err := writer.Ping(); err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("open writer: %w", err)
	}

	goose.SetBaseFS(db.Migrations)
	if err := goose.SetDialect("sqlite3"); err != nil {
		_ = writer.Close()
		return nil, err
	}
	if err := goose.Up(writer, "migrations"); err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("migrate up: %w", err)
	}

	tmp := &Store{WriterDB: writer, WriteQ: sqlcdb.New(writer), dbPath: dbPath}
	if err := tmp.NormalizeDays(context.Background()); err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("normalize days: %w", err)
	}
	if err := tmp.RepairStates(context.Background()); err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("repair states: %w", err)
	}

	reader, err := sql.Open("sqlite", dsn(dbPath, true))
	if err != nil {
		_ = writer.Close()
		return nil, err
	}
	n := runtime.NumCPU()
	if n < 4 {
		n = 4
	}
	reader.SetMaxOpenConns(n)
	if err := reader.Ping(); err != nil {
		_ = reader.Close()
		_ = writer.Close()
		return nil, fmt.Errorf("open reader: %w", err)
	}

	if err := repairDBFiles(dbPath); err != nil {
		_ = reader.Close()
		_ = writer.Close()
		return nil, err
	}

	return &Store{
		WriterDB: writer,
		ReaderDB: reader,
		WriteQ:   sqlcdb.New(writer),
		ReadQ:    sqlcdb.New(reader),
		dbPath:   dbPath,
	}, nil
}

func (s *Store) WithWriteTx(ctx context.Context, fn func(*sqlcdb.Queries) error) error {
	tx, err := s.WriterDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(s.WriteQ.WithTx(tx)); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) SnapshotDB(ctx context.Context, backupDir string) error {
	dest := filepath.Join(backupDir, fmt.Sprintf("task-app-%s.db", time.Now().UTC().Format("20060102-150405")))
	if !strings.HasPrefix(dest, backupDir) {
		return fmt.Errorf("backup path escaped backup dir")
	}
	if strings.ContainsAny(dest, "'\x00") {
		return fmt.Errorf("invalid backup path")
	}
	_, err := s.WriterDB.ExecContext(ctx, "VACUUM INTO ?", dest)
	if err != nil {
		return err
	}
	return platform.RepairFile(dest)
}

func (s *Store) Close() error {
	var first error
	if s.ReaderDB != nil {
		if err := s.ReaderDB.Close(); err != nil {
			first = err
		}
	}
	if s.WriterDB != nil {
		if err := s.WriterDB.Close(); err != nil && first == nil {
			first = err
		}
	}
	_ = repairDBFiles(s.dbPath)
	return first
}

func repairDBFiles(dbPath string) error {
	for _, path := range []string{dbPath, dbPath + "-wal", dbPath + "-shm"} {
		if err := platform.RepairFile(path); err != nil {
			return err
		}
	}
	return nil
}

func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
