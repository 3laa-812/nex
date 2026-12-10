// Package partitions keeps the monthly range partitions of the platform's
// append-only tables ahead of time. Rows that land in a DEFAULT partition mean
// a partition is missing, and the daily job reports them as an alert
// (backend design §5, docs/BE/03-database.md "Partitioned tables").
package partitions

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AheadMonths is how many future months the job keeps ready. The design asks
// for at least three months ahead.
const AheadMonths = 3

// Table is one partitioned table and the prefix its partitions are named with.
type Table struct {
	Schema string
	Name   string
	Prefix string
}

// The partitioned tables the daily job maintains.
var (
	Outbox   = Table{Schema: "platform", Name: "outbox", Prefix: "outbox"}
	AuditLog = Table{Schema: "platform", Name: "audit_log", Prefix: "audit_log"}
)

// tables is the set Ensure maintains.
var tables = []Table{Outbox, AuditLog}

// Month is a calendar month in UTC. Partition names are month based:
// outbox_2027_01 covers [2027-01-01, 2027-02-01).
type Month struct {
	Year  int
	Month time.Month
}

// MonthOf returns the month that contains t.
func MonthOf(t time.Time) Month {
	t = t.UTC()
	return Month{Year: t.Year(), Month: t.Month()}
}

// Add returns the month n months after m.
func (m Month) Add(n int) Month {
	t := m.Start().AddDate(0, n, 0)
	return Month{Year: t.Year(), Month: t.Month()}
}

// Start is the first instant of the month.
func (m Month) Start() time.Time {
	return time.Date(m.Year, m.Month, 1, 0, 0, 0, 0, time.UTC)
}

// End is the first instant of the next month, exclusive.
func (m Month) End() time.Time {
	return m.Start().AddDate(0, 1, 0)
}

// PartitionName returns the partition name for this month.
func (m Month) PartitionName(prefix string) string {
	return fmt.Sprintf("%s_%04d_%02d", prefix, m.Year, int(m.Month))
}

// parsePartition reads a partition name back into a month. It accepts only the
// exact shape the job creates, so a hand-made table is never dropped.
func parsePartition(prefix, name string) (Month, bool) {
	rest, ok := strings.CutPrefix(name, prefix+"_")
	if !ok {
		return Month{}, false
	}
	year, month, ok := strings.Cut(rest, "_")
	if !ok || len(year) != 4 || len(month) != 2 {
		return Month{}, false
	}
	y, err := strconv.Atoi(year)
	if err != nil {
		return Month{}, false
	}
	mo, err := strconv.Atoi(month)
	if err != nil || mo < 1 || mo > 12 {
		return Month{}, false
	}
	return Month{Year: y, Month: time.Month(mo)}, true
}

// Report is what one Ensure run did. DefaultRows counts rows that landed in a
// *_default partition; a non-zero count is an alert.
type Report struct {
	Created     []string
	DefaultRows map[string]int64
}

// Manager ensures and inspects partitions.
type Manager struct {
	pool  *pgxpool.Pool
	ahead int
}

// NewManager returns a Manager that keeps AheadMonths ready.
func NewManager(pool *pgxpool.Pool) *Manager {
	return &Manager{pool: pool, ahead: AheadMonths}
}

// Ensure runs for the current time.
func (m *Manager) Ensure(ctx context.Context) (Report, error) {
	return m.EnsureAt(ctx, time.Now())
}

// EnsureAt creates the current month and m.ahead future months for every
// maintained table, then counts the rows in the default partitions. It is safe
// to run many times and from many workers.
func (m *Manager) EnsureAt(ctx context.Context, now time.Time) (Report, error) {
	report := Report{DefaultRows: make(map[string]int64, len(tables))}
	start := MonthOf(now)
	for _, t := range tables {
		for i := 0; i <= m.ahead; i++ {
			month := start.Add(i)
			name := month.PartitionName(t.Prefix)
			exists, err := m.exists(ctx, t, name)
			if err != nil {
				return Report{}, err
			}
			if !exists {
				if err := m.create(ctx, t, month); err != nil {
					return Report{}, err
				}
				report.Created = append(report.Created, t.Schema+"."+name)
			}
		}
		n, err := m.defaultRows(ctx, t)
		if err != nil {
			return Report{}, err
		}
		report.DefaultRows[t.Schema+"."+t.Name] = n
	}
	return report, nil
}

func (m *Manager) exists(ctx context.Context, t Table, name string) (bool, error) {
	var found *string
	if err := m.pool.QueryRow(ctx, `SELECT to_regclass($1)::text`, t.Schema+"."+name).Scan(&found); err != nil {
		return false, fmt.Errorf("partitions: look up %s.%s: %w", t.Schema, name, err)
	}
	return found != nil, nil
}

func (m *Manager) create(ctx context.Context, t Table, month Month) error {
	// Identifiers and bounds are built from validated values only, never from
	// input: partition DDL cannot take bind parameters.
	stmt := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s PARTITION OF %s FOR VALUES FROM (%s) TO (%s)",
		pgx.Identifier{t.Schema, month.PartitionName(t.Prefix)}.Sanitize(),
		pgx.Identifier{t.Schema, t.Name}.Sanitize(),
		quoteTime(month.Start()),
		quoteTime(month.End()),
	) //nolint:gosec // G201: format values are generated, not user input
	if _, err := m.pool.Exec(ctx, stmt); err != nil {
		return fmt.Errorf("partitions: create %s.%s: %w", t.Schema, month.PartitionName(t.Prefix), err)
	}
	return nil
}

func (m *Manager) defaultRows(ctx context.Context, t Table) (int64, error) {
	stmt := "SELECT count(*) FROM " + pgx.Identifier{t.Schema, t.Name + "_default"}.Sanitize()
	var n int64
	if err := m.pool.QueryRow(ctx, stmt).Scan(&n); err != nil {
		return 0, fmt.Errorf("partitions: count %s.%s_default: %w", t.Schema, t.Name, err)
	}
	return n, nil
}

// Old returns the partitions of t that end at or before cutoff, oldest first.
// Names it does not recognise are skipped.
func (m *Manager) Old(ctx context.Context, t Table, cutoff time.Time) ([]string, error) {
	rows, err := m.pool.Query(ctx, `
		SELECT c.relname
		FROM pg_inherits i
		JOIN pg_class c ON c.oid = i.inhrelid
		JOIN pg_class p ON p.oid = i.inhparent
		JOIN pg_namespace n ON n.oid = p.relnamespace
		WHERE n.nspname = $1 AND p.relname = $2
		ORDER BY c.relname`, t.Schema, t.Name)
	if err != nil {
		return nil, fmt.Errorf("partitions: list %s.%s: %w", t.Schema, t.Name, err)
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("partitions: scan %s.%s: %w", t.Schema, t.Name, err)
		}
		month, ok := parsePartition(t.Prefix, name)
		if !ok || month.End().After(cutoff) {
			continue
		}
		out = append(out, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("partitions: list %s.%s: %w", t.Schema, t.Name, err)
	}
	return out, nil
}

// quoteTime renders a timestamp literal for partition bounds.
func quoteTime(t time.Time) string {
	return "'" + t.UTC().Format("2006-01-02 15:04:05-07:00") + "'"
}
