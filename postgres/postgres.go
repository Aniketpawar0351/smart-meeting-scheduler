package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/file"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/Aniketpawar0351/smart-meeting-scheduler/config"
	"github.com/jmoiron/sqlx"
)

type DBStore struct {
	DB     *sqlx.DB
	db     *sqlx.DB
	ctx    context.Context // background context
	p      *pgxpool.Pool
	l      *slog.Logger // logger
	cancel func()       // cancel background context

	cfg *config.DBCfg

	Now func() time.Time
}

func NewDB(cfg *config.DBCfg, l *slog.Logger) *DBStore {
	db := &DBStore{
		cfg: cfg,
		Now: time.Now,
		l:   l,
	}
	db.ctx, db.cancel = context.WithCancel(context.Background())
	return db
}

// Modify the Open function to accept optional database name
func (s *DBStore) Open(dbName ...string) error {
	// Determine which database name to use
	name := s.cfg.Name // Default to cfg.Name
	if len(dbName) > 0 && dbName[0] != "" {
		name = dbName[0] // Use the provided name if available
	}

	// Construct the base connection string using parameters
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s",
		s.cfg.Host, s.cfg.Username, s.cfg.Password, name)

	// Add port if provided
	if s.cfg.Port != "" {
		dsn += fmt.Sprintf(" port=%s", s.cfg.Port)
	}

	// Add sslmode if provided
	if s.cfg.SSLMode != "" {
		dsn += fmt.Sprintf(" sslmode=%s", s.cfg.SSLMode)
	}

	var err error
	if s.db, err = s.newPool(dsn); err != nil {
		s.l.Error("unable to get the new pool", "err", err)
		return err
	}

	if err := s.p.Ping(s.ctx); err != nil {
		s.l.Error("unable to ping the db", "err", err)
		return fmt.Errorf("error connecting to the database: %w", err)
	}

	// TODO: remove after complete migration
	s.DB = s.db

	if err := s.migrate("./postgres/migration"); err != nil {
		s.l.Error("unable to run the migrations", "err", err)
		return fmt.Errorf("migrate: %w", err)
	}

	return nil
}
func (s *DBStore) Close() error {
	log.Print("closing the db store")
	s.cancel()

	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// newPool creates a new pgxpool and wraps it with sqlx
func (s *DBStore) newPool(connString string) (*sqlx.DB, error) {
	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		s.l.Error("error parsing connection string")
		return nil, fmt.Errorf("parsing connection string: %w", err)
	}

	// Set pool configuration
	cfg.MaxConns = 50
	cfg.MinConns = 10
	cfg.MaxConnLifetime = time.Hour
	cfg.MaxConnIdleTime = 30 * time.Minute
	cfg.HealthCheckPeriod = time.Minute

	if s.p, err = pgxpool.NewWithConfig(s.ctx, cfg); err != nil {
		s.l.Error("error creating a pgxpool", "err", err)
		return nil, fmt.Errorf("creating pool: %w", err)
	}

	// Create a *sql.DB instance using the stdlib adapter
	db := stdlib.OpenDBFromPool(s.p)

	// Wrap with sqlx
	return sqlx.NewDb(db, "pgx"), nil
}

func (s *DBStore) migrate(migrationPath string) error {
	driver, err := postgres.WithInstance(s.db.DB, &postgres.Config{})
	if err != nil {
		s.l.Error("unable to create driver")
		return err
	}

	absPath, err := filepath.Abs(migrationPath)
	if err != nil {
		s.l.Error("unable to create abs path")
		return err
	}

	// migrationPath should be starting from root of the project
	sourceInstance, err := (&file.File{}).Open("file://" + absPath)
	if err != nil {
		s.l.Error("unable to create source instance")
		return err
	}

	m, err := migrate.NewWithInstance("file", sourceInstance, "pgx", driver)
	if err != nil {
		s.l.Error("unable to migrate")
		return err
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}

	return nil
}

func (store *DBStore) BeginTx(ctx context.Context, opts *sql.TxOptions) (*Tx, error) {
	tx, err := store.db.BeginTxx(ctx, opts)
	if err != nil {
		return nil, err
	}

	return &Tx{
		Tx:    tx,
		store: store,
		now:   store.Now().UTC().Truncate(time.Second),
		l:     store.l,
	}, nil
}

type Tx struct {
	*sqlx.Tx
	store *DBStore
	l     *slog.Logger
	now   time.Time
}

func (t *Tx) NamedQueryRowContext(
	ctx context.Context,
	query string,
	params map[string]interface{},
) {
	panic("unimplemented")
}

func FormatLimitOffset(limit, offset uint) string {
	if limit > 0 && offset > 0 {
		return fmt.Sprintf(`LIMIT %d OFFSET %d`, limit, offset)
	} else if limit > 0 {
		return fmt.Sprintf(`LIMIT %d`, limit)
	} else if offset > 0 {
		return fmt.Sprintf(`OFFSET %d`, offset)
	}
	return ""
}

// NullTime represents a helper wrapper for time.Time. It automatically converts
// time fields to/from RFC 3339 format. Also supports NULL for zero time.
type NullTime time.Time
