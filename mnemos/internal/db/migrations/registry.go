package migrations

import (
	"database/sql"
	"fmt"
	"strings"
)

// Migration represents a database migration
type Migration struct {
	Version     int
	Description string
	Up          string
	Down        string
}

// Registry holds all migrations
var Registry = []Migration{
	{
		Version:     1,
		Description: "Initial schema",
		Up: `CREATE TABLE IF NOT EXISTS schema_version (
			version INTEGER PRIMARY KEY,
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			description TEXT
		);`,
		Down: `DROP TABLE IF EXISTS schema_version;`,
	},
}

// RunMigrations executes all pending migrations
func RunMigrations(db *sql.DB) error {
	for _, migration := range Registry {
		if err := runMigration(db, migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", migration.Version, err)
		}
	}
	return nil
}

// splitStatements splits a SQL string into individual statements.
// It handles:
//   - Line comments (-- ...)
//   - String literals ('...')
//   - Trigger bodies (BEGIN...END) where ; does not end the statement
func splitStatements(input string) []string {
	var out []string
	var cur strings.Builder
	n := len(input)
	depth := 0        // BEGIN...END nesting level
	inStr := false    // inside a string literal
	inComment := false // inside a -- line comment

	flush := func() {
		s := strings.TrimSpace(cur.String())
		if s != "" && s != ";" {
			out = append(out, strings.TrimSuffix(s, ";"))
		}
		cur.Reset()
	}

	for i := 0; i < n; i++ {
		ch := input[i]

		// Enter line comment
		if !inStr && !inComment && ch == '-' && i+1 < n && input[i+1] == '-' {
			inComment = true
			cur.WriteByte(ch)
			continue
		}
		// Exit line comment at newline
		if inComment {
			cur.WriteByte(ch)
			if ch == '\n' {
				inComment = false
			}
			continue
		}
		// String literal toggle (simple — no escaped quotes)
		if ch == '\'' {
			inStr = !inStr
			cur.WriteByte(ch)
			continue
		}
		if inStr {
			cur.WriteByte(ch)
			continue
		}

		// Track BEGIN / END depth (case-insensitive, word-boundary check)
		if ch == 'B' || ch == 'b' || ch == 'E' || ch == 'e' {
			rest := strings.ToUpper(input[i:])
			if strings.HasPrefix(rest, "BEGIN") {
				// Only count as keyword if preceded by whitespace/start and followed by whitespace/;
				prev := i == 0 || input[i-1] == ' ' || input[i-1] == '\t' || input[i-1] == '\n'
				nextOk := i+5 >= n || input[i+5] == ' ' || input[i+5] == '\t' || input[i+5] == '\n' || input[i+5] == '\r'
				if prev && nextOk {
					depth++
				}
			} else if strings.HasPrefix(rest, "END") {
				prev := i == 0 || input[i-1] == ' ' || input[i-1] == '\t' || input[i-1] == '\n'
				nextOk := i+3 >= n || input[i+3] == ' ' || input[i+3] == '\t' || input[i+3] == '\n' || input[i+3] == ';'
				if prev && nextOk && depth > 0 {
					depth--
				}
			}
		}

		cur.WriteByte(ch)

		if ch == ';' && depth == 0 {
			flush()
		}
	}

	flush()
	return out
}

func runMigration(db *sql.DB, migration Migration) error {
	// Check if migration already applied.
	// schema_version may not exist yet (bootstrap case), so treat any scan
	// error as "not applied" rather than a hard failure.
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM schema_version WHERE version = ?", migration.Version).Scan(&count)
	if err != nil {
		count = 0 // table not yet created — run the migration
	}

	if count > 0 {
		return nil // Already applied
	}

	// Run migration — execute statements one by one so that missing
	// optional extensions (fts5, vec0) do not abort the whole migration.
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, stmt := range splitStatements(migration.Up) {
		if _, err := tx.Exec(stmt); err != nil {
			upper := strings.ToLower(err.Error())
			// Skip virtual-table creation when the SQLite extension is absent.
			if strings.Contains(stmt, "VIRTUAL TABLE") &&
				(strings.Contains(upper, "no such module") || strings.Contains(upper, "unknown function")) {
				continue
			}
			return fmt.Errorf("statement failed: %w\nSQL: %s", err, stmt)
		}
	}

	_, err = tx.Exec(
		"INSERT INTO schema_version (version, description) VALUES (?, ?)",
		migration.Version,
		migration.Description,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}
