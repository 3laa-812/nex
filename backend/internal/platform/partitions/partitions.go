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

// AheadWeeks is how many future weeks the job keeps ready for weekly tables.
// Twelve weeks cover the same three-month horizon.
const AheadWeeks = 12

// Table is one partitioned table and the prefix its partitions are named with.
// Weekly tables are partitioned by ISO week; all other tables by month.
type Table struct {
	Schema string
	Name   string
	Prefix string
	Weekly bool
}

// The partitioned tables the daily job maintains.
var (
	Outbox       = Table{Schema: "platform", Name: "outbox", Prefix: "outbox"}
	AuditLog     = Table{Schema: "platform", Name: "audit_log", Prefix: "audit_log"}
	RoomsMessage = Table{Schema: "rooms", Name: "messages", Prefix: "messages", Weekly: true}
)

// tables is the set Ensure maintains.
var tables = []Table{Outbox, AuditLog, RoomsMessage}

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

// Week is a Monday-to-Monday week in UTC. Partition names include the Monday
// date: messages_2026_12_21 covers [2026-12-21, 2026-12-28).
type Week struct {
	Start time.Time
}

// WeekOf returns the week that contains t.
func WeekOf(t time.Time) Week {
	t = t.UTC()
	days := (int(t.Weekday()) + 6) % 7 // Monday = 0
	day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return Week{Start: day.AddDate(0, 0, -days)}
}

// Add returns the week n weeks after w.
func (w Week) Add(n int) Week {
	return Week{Start: w.Start.AddDate(0, 0, 7*n)}
}

// End is the next Monday, exclusive.
func (w Week) End() time.Time {
	return w.Start.AddDate(0, 0, 7)
}

// PartitionName returns the partition name for this week.
func (w Week) PartitionName(prefix string) string {
	return fmt.Sprintf("%s_%04d_%02d_%02d", prefix, w.Start.Year(), int(w.Start.Month()), w.Start.Day())
}

// parseWeekPartition reads a weekly partition name back into a week.
func parseWeekPartition(prefix, name string) (Week, bool) {
	rest, ok := strings.CutPrefix(name, prefix+"_")
	if !ok {
		return Week{}, false
	}
	parts := strings.Split(rest, "_")
	if len(parts) != 3 || len(parts[0]) != 4 || len(parts[1]) != 2 || len(parts[2]) != 2 {
		return Week{}, false
	}
	y, err1 := strconv.Atoi(parts[0])
	mo, err2 := strconv.Atoi(parts[1])
	d, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil || mo < 1 || mo > 12 || d < 1 || d > 31 {
		return Week{}, false
	}
	start := time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.UTC)
	if start.Day() != d || start.Month() != time.Month(mo) || start.Weekday() != time.Monday {
		return Week{}, false
	}
	return Week{Start: start}, true
}

// Report is what one Ensure run did. DefaultRows counts rows that landed in a
// *_default partition; a non-zero count is an alert.
type Report struct {
	Created     []string
	DefaultRows map[string]int64
}

// Manager ensures and inspects partitions.
type Manager struct {
	pool       *pgxpool.Pool
	ahead      int
	aheadWeeks int
}

// NewManager returns a Manager that keeps AheadMonths and AheadWeeks ready.
func NewManager(pool *pgxpool.Pool) *Manager {
	return &Manager{pool: pool, ahead: AheadMonths, aheadWeeks: AheadWeeks}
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
	for _, t := range tables {
		if t.Weekly {
			start := WeekOf(now)
			for i := 0; i <= m.aheadWeeks; i++ {
				week := start.Add(i)
				name := week.PartitionName(t.Prefix)
				exists, err := m.exists(ctx, t, name)
				if err != nil {
					return Report{}, err
				}
				if !exists {
					if err := m.create(ctx, t, name, week.Start, week.End()); err != nil {
						return Report{}, err
					}
					report.Created = append(report.Created, t.Schema+"."+name)
				}
			}
		} else {
			start := MonthOf(now)
			for i := 0; i <= m.ahead; i++ {
				month := start.Add(i)
				name := month.PartitionName(t.Prefix)
				exists, err := m.exists(ctx, t, name)
				if err != nil {
					return Report{}, err
				}
				if !exists {
					if err := m.create(ctx, t, name, month.Start(), month.End()); err != nil {
						return Report{}, err
					}
					report.Created = append(report.Created, t.Schema+"."+name)
				}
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

func (m *Manager) create(ctx context.Context, t Table, name string, start, end time.Time) error {
	// Identifiers and bounds are built from validated values only, never from
	// input: partition DDL cannot take bind parameters.
	stmt := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s PARTITION OF %s FOR VALUES FROM (%s) TO (%s)",
		pgx.Identifier{t.Schema, name}.Sanitize(),
		pgx.Identifier{t.Schema, t.Name}.Sanitize(),
		quoteTime(start),
		quoteTime(end),
	) //nolint:gosec // G201: format values are generated, not user input
	if _, err := m.pool.Exec(ctx, stmt); err != nil {
		return fmt.Errorf("partitions: create %s.%s: %w", t.Schema, name, err)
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
		if t.Weekly {
			week, ok := parseWeekPartition(t.Prefix, name)
			if !ok || week.End().After(cutoff) {
				continue
			}
		} else {
			month, ok := parsePartition(t.Prefix, name)
			if !ok || month.End().After(cutoff) {
				continue
			}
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
