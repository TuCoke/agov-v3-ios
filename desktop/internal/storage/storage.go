package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"autogov.dev/agov-cloud/shared/protocol"
	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			applied_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS device_groups (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			sort_order INTEGER NOT NULL DEFAULT 0
		);`,
		`INSERT OR IGNORE INTO device_groups (id, name, sort_order) VALUES ('default', '默认分组', 0);`,
		`CREATE TABLE IF NOT EXISTS devices (
			id TEXT PRIMARY KEY,
			platform TEXT NOT NULL,
			transport TEXT NOT NULL,
			endpoint TEXT NOT NULL,
			token TEXT NOT NULL DEFAULT '',
			model TEXT NOT NULL DEFAULT '',
			os_version TEXT NOT NULL DEFAULT '',
			alias TEXT NOT NULL DEFAULT '',
			group_id TEXT NOT NULL DEFAULT 'default',
			tags_json TEXT NOT NULL DEFAULT '[]',
			width INTEGER NOT NULL DEFAULT 0,
			height INTEGER NOT NULL DEFAULT 0,
			last_seen TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS window_geometries (
			device_id TEXT PRIMARY KEY,
			x INTEGER NOT NULL,
			y INTEGER NOT NULL,
			width INTEGER NOT NULL,
			height INTEGER NOT NULL,
			pinned INTEGER NOT NULL DEFAULT 0
		);`,
		`CREATE TABLE IF NOT EXISTS scripts (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			version TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			platforms_json TEXT NOT NULL DEFAULT '[]',
			sha256 TEXT NOT NULL,
			file_path TEXT NOT NULL,
			size_bytes INTEGER NOT NULL DEFAULT 0,
			params_schema_json TEXT NOT NULL DEFAULT '{}',
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS recorded_scripts (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			steps_json TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS task_runs (
			id TEXT PRIMARY KEY,
			script_id TEXT NOT NULL,
			script_name TEXT NOT NULL,
			version TEXT NOT NULL,
			device_id TEXT NOT NULL,
			display_id INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL,
			params_json TEXT NOT NULL DEFAULT '{}',
			exit_code INTEGER NOT NULL DEFAULT 0,
			error TEXT NOT NULL DEFAULT '',
			started_at TEXT NOT NULL,
			ended_at TEXT NOT NULL DEFAULT ''
		);`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("migrate sqlite: %w", err)
		}
	}
	_, _ = s.db.Exec(`INSERT OR IGNORE INTO schema_migrations (version, applied_at) VALUES (1, ?)`, time.Now().UTC().Format(time.RFC3339))
	return nil
}

// --- Groups ---

func (s *Store) ListGroups() ([]protocol.DeviceGroup, error) {
	rows, err := s.db.Query(`SELECT id, name, sort_order FROM device_groups ORDER BY sort_order ASC, name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []protocol.DeviceGroup{}
	for rows.Next() {
		var g protocol.DeviceGroup
		if err := rows.Scan(&g.ID, &g.Name, &g.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *Store) UpsertGroup(g protocol.DeviceGroup) error {
	if g.ID == "" || g.Name == "" {
		return errors.New("group id and name are required")
	}
	_, err := s.db.Exec(
		`INSERT INTO device_groups (id, name, sort_order) VALUES (?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET name=excluded.name, sort_order=excluded.sort_order`,
		g.ID, g.Name, g.SortOrder,
	)
	return err
}

func (s *Store) DeleteGroup(id string) error {
	if id == "default" {
		return errors.New("cannot delete default group")
	}
	if _, err := s.db.Exec(`UPDATE devices SET group_id='default' WHERE group_id=?`, id); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM device_groups WHERE id=?`, id)
	return err
}

// --- Devices ---

func (s *Store) ListDevices() ([]protocol.Device, error) {
	rows, err := s.db.Query(`SELECT id, platform, transport, endpoint, token, model, os_version, alias, group_id, tags_json, width, height, last_seen FROM devices ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []protocol.Device{}
	for rows.Next() {
		var d protocol.Device
		var tagsJSON, lastSeen string
		if err := rows.Scan(&d.ID, &d.Platform, &d.Transport, &d.Endpoint, &d.Token, &d.Model, &d.OSVersion, &d.Alias, &d.GroupID, &tagsJSON, &d.Width, &d.Height, &lastSeen); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(tagsJSON), &d.Tags)
		d.LastSeen, _ = time.Parse(time.RFC3339, lastSeen)
		d.Battery = -1
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) UpsertDevice(d protocol.Device) error {
	if d.GroupID == "" {
		d.GroupID = "default"
	}
	tagsJSON, _ := json.Marshal(d.Tags)
	if len(tagsJSON) == 0 || string(tagsJSON) == "null" {
		tagsJSON = []byte("[]")
	}
	lastSeen := d.LastSeen
	if lastSeen.IsZero() {
		lastSeen = time.Now().UTC()
	}
	_, err := s.db.Exec(`
		INSERT INTO devices (id, platform, transport, endpoint, token, model, os_version, alias, group_id, tags_json, width, height, last_seen)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			platform=excluded.platform,
			transport=excluded.transport,
			endpoint=excluded.endpoint,
			token=CASE WHEN excluded.token != '' THEN excluded.token ELSE devices.token END,
			model=CASE WHEN excluded.model != '' THEN excluded.model ELSE devices.model END,
			os_version=CASE WHEN excluded.os_version != '' THEN excluded.os_version ELSE devices.os_version END,
			alias=CASE WHEN excluded.alias != '' THEN excluded.alias ELSE devices.alias END,
			group_id=CASE WHEN excluded.group_id != '' THEN excluded.group_id ELSE devices.group_id END,
			tags_json=CASE WHEN excluded.tags_json != '[]' THEN excluded.tags_json ELSE devices.tags_json END,
			width=CASE WHEN excluded.width > 0 THEN excluded.width ELSE devices.width END,
			height=CASE WHEN excluded.height > 0 THEN excluded.height ELSE devices.height END,
			last_seen=excluded.last_seen`,
		d.ID, d.Platform, d.Transport, d.Endpoint, d.Token, d.Model, d.OSVersion, d.Alias, d.GroupID, string(tagsJSON), d.Width, d.Height, lastSeen.UTC().Format(time.RFC3339),
	)
	return err
}

func (s *Store) UpdateDeviceMeta(id string, req protocol.UpdateDeviceRequest) error {
	if req.Alias != nil {
		if _, err := s.db.Exec(`UPDATE devices SET alias=? WHERE id=?`, *req.Alias, id); err != nil {
			return err
		}
	}
	if req.GroupID != nil && *req.GroupID != "" {
		if _, err := s.db.Exec(`UPDATE devices SET group_id=? WHERE id=?`, *req.GroupID, id); err != nil {
			return err
		}
	}
	if req.Tags != nil {
		b, _ := json.Marshal(req.Tags)
		if _, err := s.db.Exec(`UPDATE devices SET tags_json=? WHERE id=?`, string(b), id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) DeleteDevice(id string) error {
	_, err := s.db.Exec(`DELETE FROM devices WHERE id=?`, id)
	return err
}

// --- Window Geometry ---

func (s *Store) SaveWindowGeometry(g protocol.WindowGeometry) error {
	pinned := 0
	if g.Pinned {
		pinned = 1
	}
	_, err := s.db.Exec(`
		INSERT INTO window_geometries (device_id, x, y, width, height, pinned)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(device_id) DO UPDATE SET x=excluded.x, y=excluded.y, width=excluded.width, height=excluded.height, pinned=excluded.pinned`,
		g.DeviceID, g.X, g.Y, g.Width, g.Height, pinned,
	)
	return err
}

func (s *Store) GetWindowGeometry(deviceID string) (*protocol.WindowGeometry, error) {
	var g protocol.WindowGeometry
	var pinned int
	err := s.db.QueryRow(`SELECT device_id, x, y, width, height, pinned FROM window_geometries WHERE device_id=?`, deviceID).
		Scan(&g.DeviceID, &g.X, &g.Y, &g.Width, &g.Height, &pinned)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	g.Pinned = pinned != 0
	return &g, nil
}

// --- Scripts ---

func (s *Store) UpsertScript(r protocol.ScriptRecord) error {
	pJSON, _ := json.Marshal(r.Platforms)
	sJSON, _ := json.Marshal(r.ParamsSchema)
	if len(sJSON) == 0 || string(sJSON) == "null" {
		sJSON = []byte("{}")
	}
	updated := r.UpdatedAt
	if updated.IsZero() {
		updated = time.Now().UTC()
	}
	_, err := s.db.Exec(`
		INSERT INTO scripts (id, name, version, description, platforms_json, sha256, file_path, size_bytes, params_schema_json, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name=excluded.name, version=excluded.version, description=excluded.description,
			platforms_json=excluded.platforms_json, sha256=excluded.sha256,
			file_path=excluded.file_path, size_bytes=excluded.size_bytes,
			params_schema_json=excluded.params_schema_json, updated_at=excluded.updated_at`,
		r.ID, r.Name, r.Version, r.Description, string(pJSON), r.SHA256, r.FilePath, r.SizeBytes, string(sJSON), updated.UTC().Format(time.RFC3339),
	)
	return err
}

func (s *Store) ListScripts() ([]protocol.ScriptRecord, error) {
	rows, err := s.db.Query(`SELECT id, name, version, description, platforms_json, sha256, file_path, size_bytes, params_schema_json, updated_at FROM scripts ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []protocol.ScriptRecord{}
	for rows.Next() {
		var r protocol.ScriptRecord
		var pJSON, sJSON, updated string
		if err := rows.Scan(&r.ID, &r.Name, &r.Version, &r.Description, &pJSON, &r.SHA256, &r.FilePath, &r.SizeBytes, &sJSON, &updated); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(pJSON), &r.Platforms)
		_ = json.Unmarshal([]byte(sJSON), &r.ParamsSchema)
		r.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) GetScript(id string) (*protocol.ScriptRecord, error) {
	var r protocol.ScriptRecord
	var pJSON, sJSON, updated string
	err := s.db.QueryRow(`SELECT id, name, version, description, platforms_json, sha256, file_path, size_bytes, params_schema_json, updated_at FROM scripts WHERE id=?`, id).
		Scan(&r.ID, &r.Name, &r.Version, &r.Description, &pJSON, &r.SHA256, &r.FilePath, &r.SizeBytes, &sJSON, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(pJSON), &r.Platforms)
	_ = json.Unmarshal([]byte(sJSON), &r.ParamsSchema)
	r.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return &r, nil
}

func (s *Store) DeleteScript(id string) error {
	_, err := s.db.Exec(`DELETE FROM scripts WHERE id=?`, id)
	return err
}

// --- Recorded Scripts ---

func (s *Store) SaveRecordedScript(rec protocol.RecordedScript) error {
	stepsJSON, _ := json.Marshal(rec.Steps)
	created := rec.CreatedAt
	if created.IsZero() {
		created = time.Now().UTC()
	}
	_, err := s.db.Exec(`
		INSERT INTO recorded_scripts (id, name, steps_json, created_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name, steps_json=excluded.steps_json`,
		rec.ID, rec.Name, string(stepsJSON), created.UTC().Format(time.RFC3339),
	)
	return err
}

func (s *Store) ListRecordedScripts() ([]protocol.RecordedScript, error) {
	rows, err := s.db.Query(`SELECT id, name, steps_json, created_at FROM recorded_scripts ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []protocol.RecordedScript{}
	for rows.Next() {
		var r protocol.RecordedScript
		var stepsJSON, created string
		if err := rows.Scan(&r.ID, &r.Name, &stepsJSON, &created); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(stepsJSON), &r.Steps)
		r.CreatedAt, _ = time.Parse(time.RFC3339, created)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) DeleteRecordedScript(id string) error {
	_, err := s.db.Exec(`DELETE FROM recorded_scripts WHERE id=?`, id)
	return err
}

// --- Task Runs ---

func (s *Store) SaveTaskRun(t protocol.TaskRun) error {
	pJSON, _ := json.Marshal(t.Params)
	ended := ""
	if t.EndedAt != nil {
		ended = t.EndedAt.UTC().Format(time.RFC3339)
	}
	_, err := s.db.Exec(`
		INSERT INTO task_runs (id, script_id, script_name, version, device_id, display_id, status, params_json, exit_code, error, started_at, ended_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET status=excluded.status, exit_code=excluded.exit_code, error=excluded.error, ended_at=excluded.ended_at`,
		t.ID, t.ScriptID, t.ScriptName, t.Version, t.DeviceID, t.DisplayID, t.Status, string(pJSON), t.ExitCode, t.Error, t.StartedAt.UTC().Format(time.RFC3339), ended,
	)
	return err
}

func (s *Store) ListTaskRuns(limit int) ([]protocol.TaskRun, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.Query(`SELECT id, script_id, script_name, version, device_id, display_id, status, params_json, exit_code, error, started_at, ended_at FROM task_runs ORDER BY started_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []protocol.TaskRun{}
	for rows.Next() {
		var t protocol.TaskRun
		var pJSON, started, ended string
		if err := rows.Scan(&t.ID, &t.ScriptID, &t.ScriptName, &t.Version, &t.DeviceID, &t.DisplayID, &t.Status, &pJSON, &t.ExitCode, &t.Error, &started, &ended); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(pJSON), &t.Params)
		t.StartedAt, _ = time.Parse(time.RFC3339, started)
		if ended != "" {
			if parsed, err := time.Parse(time.RFC3339, ended); err == nil {
				t.EndedAt = &parsed
			}
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
