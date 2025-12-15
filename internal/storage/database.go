package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Database struct {
	db *sql.DB
}

type Profile struct {
	ID        int64
	URL       string
	Name      string
	Title     string
	Company   string
	Location  string
	Status    string
	CreatedAt time.Time
}

type Connection struct {
	ID         int64
	ProfileID  int64
	SentAt     time.Time
	AcceptedAt *time.Time
	Note       string
	Status     string
}

type Message struct {
	ID           int64
	ConnectionID int64
	Content      string
	SentAt       time.Time
	Status       string
}

func NewDatabase(path string) (*Database, error) {
	// Create directory if it doesn't exist
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Open database
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	database := &Database{db: db}

	// Initialize schema
	if err := database.initSchema(); err != nil {
		return nil, err
	}

	return database, nil
}

func (d *Database) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS profiles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		url TEXT UNIQUE NOT NULL,
		name TEXT,
		title TEXT,
		company TEXT,
		location TEXT,
		status TEXT DEFAULT 'discovered',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS connections (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		profile_id INTEGER NOT NULL,
		sent_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		accepted_at DATETIME,
		note TEXT,
		status TEXT DEFAULT 'pending',
		FOREIGN KEY (profile_id) REFERENCES profiles(id)
	);

	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		connection_id INTEGER NOT NULL,
		content TEXT NOT NULL,
		sent_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		status TEXT DEFAULT 'sent',
		FOREIGN KEY (connection_id) REFERENCES connections(id)
	);

	CREATE TABLE IF NOT EXISTS activity_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		action_type TEXT NOT NULL,
		details TEXT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_profiles_url ON profiles(url);
	CREATE INDEX IF NOT EXISTS idx_connections_profile ON connections(profile_id);
	CREATE INDEX IF NOT EXISTS idx_connections_status ON connections(status);
	`

	_, err := d.db.Exec(schema)
	return err
}

func (d *Database) SaveProfile(profile *Profile) error {
	query := `
		INSERT INTO profiles (url, name, title, company, location, status)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(url) DO UPDATE SET
			name = excluded.name,
			title = excluded.title,
			company = excluded.company,
			location = excluded.location
		RETURNING id
	`

	return d.db.QueryRow(
		query,
		profile.URL,
		profile.Name,
		profile.Title,
		profile.Company,
		profile.Location,
		profile.Status,
	).Scan(&profile.ID)
}

func (d *Database) GetProfileByURL(url string) (*Profile, error) {
	profile := &Profile{}
	query := `SELECT id, url, name, title, company, location, status, created_at 
	          FROM profiles WHERE url = ?`

	err := d.db.QueryRow(query, url).Scan(
		&profile.ID,
		&profile.URL,
		&profile.Name,
		&profile.Title,
		&profile.Company,
		&profile.Location,
		&profile.Status,
		&profile.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return profile, err
}

func (d *Database) SaveConnection(conn *Connection) error {
	query := `
		INSERT INTO connections (profile_id, sent_at, note, status)
		VALUES (?, ?, ?, ?)
		RETURNING id
	`

	return d.db.QueryRow(
		query,
		conn.ProfileID,
		conn.SentAt,
		conn.Note,
		conn.Status,
	).Scan(&conn.ID)
}

func (d *Database) GetDailyConnectionCount() (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM connections WHERE DATE(sent_at) = DATE('now')`
	err := d.db.QueryRow(query).Scan(&count)
	return count, err
}

func (d *Database) GetDailyMessageCount() (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM messages WHERE DATE(sent_at) = DATE('now')`
	err := d.db.QueryRow(query).Scan(&count)
	return count, err
}

func (d *Database) SaveMessage(msg *Message) error {
	query := `
		INSERT INTO messages (connection_id, content, sent_at, status)
		VALUES (?, ?, ?, ?)
		RETURNING id
	`

	return d.db.QueryRow(
		query,
		msg.ConnectionID,
		msg.Content,
		msg.SentAt,
		msg.Status,
	).Scan(&msg.ID)
}

func (d *Database) GetAcceptedConnections() ([]*Connection, error) {
	query := `
		SELECT id, profile_id, sent_at, accepted_at, note, status
		FROM connections
		WHERE status = 'accepted' AND id NOT IN (SELECT connection_id FROM messages)
	`

	rows, err := d.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var connections []*Connection
	for rows.Next() {
		conn := &Connection{}
		err := rows.Scan(
			&conn.ID,
			&conn.ProfileID,
			&conn.SentAt,
			&conn.AcceptedAt,
			&conn.Note,
			&conn.Status,
		)
		if err != nil {
			return nil, err
		}
		connections = append(connections, conn)
	}

	return connections, nil
}

func (d *Database) LogActivity(actionType, details string) error {
	query := `INSERT INTO activity_log (action_type, details) VALUES (?, ?)`
	_, err := d.db.Exec(query, actionType, details)
	return err
}

func (d *Database) Close() error {
	return d.db.Close()
}
