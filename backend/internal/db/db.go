package db

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func Connect() (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSLMODE"),
	)

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return pool, nil
}

func Migrate(pool *pgxpool.Pool) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id       SERIAL PRIMARY KEY,
			email    VARCHAR(255) NOT NULL UNIQUE,
			password VARCHAR(255) NOT NULL,
			name     VARCHAR(255) NOT NULL,
			role     VARCHAR(50) NOT NULL DEFAULT 'staff'
		)`,
		`CREATE TABLE IF NOT EXISTS events (
			id          SERIAL PRIMARY KEY,
			name        VARCHAR(255) NOT NULL,
			description TEXT,
			status      VARCHAR(50) NOT NULL DEFAULT 'pending',
			start_date  TIMESTAMPTZ,
			end_date    TIMESTAMPTZ,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS client_name VARCHAR(255) DEFAULT ''`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS client_email VARCHAR(255) DEFAULT ''`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS client_phone VARCHAR(50) DEFAULT ''`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS client_company VARCHAR(255) DEFAULT ''`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS event_type VARCHAR(50) DEFAULT 'conference'`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS setup_date TIMESTAMPTZ`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS teardown_date TIMESTAMPTZ`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS attendee_count INTEGER DEFAULT 0`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS catering_required BOOLEAN DEFAULT false`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS av_required BOOLEAN DEFAULT false`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS special_requirements TEXT DEFAULT ''`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS internal_notes TEXT DEFAULT ''`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS quote_total DECIMAL(10,2) DEFAULT 0`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS quote_breakdown JSONB DEFAULT '{}'`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS status_label VARCHAR(50) DEFAULT 'Draft'`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS change_log JSONB DEFAULT '[]'`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS document_urls JSONB DEFAULT '[]'`,
		`CREATE TABLE IF NOT EXISTS spaces (
			id          SERIAL PRIMARY KEY,
			name        VARCHAR(255) NOT NULL,
			capacity    INT NOT NULL DEFAULT 0,
			location    VARCHAR(255),
			status      VARCHAR(50) NOT NULL DEFAULT 'available',
			floor       INT NOT NULL DEFAULT 0,
			layout_json TEXT DEFAULT '{}',
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE spaces ADD COLUMN IF NOT EXISTS floor INT NOT NULL DEFAULT 0`,
		`ALTER TABLE spaces ADD COLUMN IF NOT EXISTS layout_json TEXT DEFAULT '{}'`,
		// Floors: first-class plans with an uploadable background image
		`CREATE TABLE IF NOT EXISTS floors (
			id            SERIAL PRIMARY KEY,
			name          VARCHAR(255) NOT NULL,
			level         INT NOT NULL DEFAULT 0,
			image_url     TEXT DEFAULT '',
			display_order INT NOT NULL DEFAULT 0,
			status        VARCHAR(50) NOT NULL DEFAULT 'active',
			created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		// Spaces live on a floor, occupy a clickable region, and offer amenities
		`ALTER TABLE spaces ADD COLUMN IF NOT EXISTS floor_id INT REFERENCES floors(id)`,
		`ALTER TABLE spaces ADD COLUMN IF NOT EXISTS region_json TEXT DEFAULT ''`,
		`ALTER TABLE spaces ADD COLUMN IF NOT EXISTS amenities JSONB DEFAULT '[]'`,
		// Room shape, media galleries, and bookable window
		`ALTER TABLE spaces ADD COLUMN IF NOT EXISTS shape VARCHAR(20) DEFAULT 'rect'`,
		`ALTER TABLE spaces ADD COLUMN IF NOT EXISTS images JSONB DEFAULT '[]'`,
		`ALTER TABLE spaces ADD COLUMN IF NOT EXISTS documents JSONB DEFAULT '[]'`,
		`ALTER TABLE spaces ADD COLUMN IF NOT EXISTS available_from DATE`,
		`ALTER TABLE spaces ADD COLUMN IF NOT EXISTS available_to DATE`,
		// Manager-defined recurring daily timetables offered for a space
		`CREATE TABLE IF NOT EXISTS space_slots (
			id            SERIAL PRIMARY KEY,
			space_id      INT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
			label         VARCHAR(100) NOT NULL,
			start_time    TIME NOT NULL,
			end_time      TIME NOT NULL,
			display_order INT NOT NULL DEFAULT 0
		)`,
		// One row per reserved (day, slot); times denormalized so history survives slot edits
		`CREATE TABLE IF NOT EXISTS event_slots (
			id         SERIAL PRIMARY KEY,
			event_id   INT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
			space_id   INT REFERENCES spaces(id),
			slot_date  DATE NOT NULL,
			start_time TIME NOT NULL,
			end_time   TIME NOT NULL,
			label      VARCHAR(100) DEFAULT ''
		)`,
		// Link a requested event to a space (added after spaces table exists)
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS space_id INT REFERENCES spaces(id)`,
		`CREATE TABLE IF NOT EXISTS assets (
			id          SERIAL PRIMARY KEY,
			name        VARCHAR(255) NOT NULL,
			category    VARCHAR(100),
			quantity    INT NOT NULL DEFAULT 0,
			available   INT NOT NULL DEFAULT 0,
			status      VARCHAR(50) NOT NULL DEFAULT 'available',
			space_id    INT REFERENCES spaces(id),
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE assets ADD COLUMN IF NOT EXISTS available INT NOT NULL DEFAULT 0`,
		`CREATE TABLE IF NOT EXISTS tasks (
			id          SERIAL PRIMARY KEY,
			title       VARCHAR(255) NOT NULL,
			description TEXT,
			status      VARCHAR(50) NOT NULL DEFAULT 'todo',
			priority    VARCHAR(20) NOT NULL DEFAULT 'medium',
			event_id    INT REFERENCES events(id),
			assigned_to VARCHAR(255),
			due_date    TIMESTAMPTZ,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,

		// Security & audit tables
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id          SERIAL PRIMARY KEY,
			user_id     INT,
			user_email  VARCHAR(255),
			user_role   VARCHAR(50),
			action      VARCHAR(100) NOT NULL,
			entity_type VARCHAR(100),
			entity_id   INT,
			details     JSONB DEFAULT '{}',
			ip_address  VARCHAR(45),
			user_agent  TEXT,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS active_sessions (
			id          SERIAL PRIMARY KEY,
			user_id     INT,
			token_hash  VARCHAR(64),
			ip_address  VARCHAR(45),
			user_agent  TEXT,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			is_valid    BOOLEAN DEFAULT true
		)`,
		`CREATE TABLE IF NOT EXISTS login_attempts (
			ip_address    VARCHAR(45) PRIMARY KEY,
			attempt_count INT DEFAULT 0,
			first_attempt TIMESTAMPTZ,
			locked_until  TIMESTAMPTZ
		)`,
		`CREATE TABLE IF NOT EXISTS asset_movements (
			id            SERIAL PRIMARY KEY,
			asset_id      INT REFERENCES assets(id),
			from_location VARCHAR(255),
			to_location   VARCHAR(255),
			moved_by      VARCHAR(255),
			reason        TEXT,
			event_id      INT,
			moved_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,

		// ALTER users table
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS last_login_at TIMESTAMPTZ`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS login_count INT DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS created_by VARCHAR(255)`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS avatar_initials VARCHAR(10)`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`,

		// Unified users table — add customer columns
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS phone VARCHAR(50) DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS company VARCHAR(255) DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS is_verified BOOLEAN DEFAULT false`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`,

		// Migrate customer_users data if table exists, then drop it
		`DO $$ BEGIN
			IF EXISTS (SELECT FROM information_schema.tables WHERE table_name='customer_users') THEN
				INSERT INTO users (name, email, password, role, phone, company, created_at, last_login_at, login_count)
				SELECT name, email, password_hash, 'customer', COALESCE(phone,''), COALESCE(company,''), created_at, last_login_at, COALESCE(login_count,0)
				FROM customer_users WHERE email NOT IN (SELECT email FROM users);
				DROP TABLE IF EXISTS customer_users CASCADE;
			END IF;
		END $$`,

		`ALTER TABLE events ADD COLUMN IF NOT EXISTS ref_number VARCHAR(20) UNIQUE`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS submitted_by_customer_id INT`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS customer_visible BOOLEAN DEFAULT true`,
		`UPDATE events SET description = '' WHERE description IS NULL`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS quote_history JSONB DEFAULT '[]'`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS materials_status VARCHAR(50) DEFAULT 'none'`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS custom_layout_json TEXT DEFAULT '[]'`,
		`ALTER TABLE events ADD COLUMN IF NOT EXISTS custom_layout_notes TEXT DEFAULT ''`,

		// FK after column exists (idempotent)
		`DO $$ BEGIN
			IF NOT EXISTS (SELECT FROM pg_constraint WHERE conname='events_submitted_by_customer_id_fkey') THEN
				ALTER TABLE events ADD CONSTRAINT events_submitted_by_customer_id_fkey
					FOREIGN KEY (submitted_by_customer_id) REFERENCES users(id);
			END IF;
		END $$`,

		`ALTER TABLE events ADD COLUMN IF NOT EXISTS space_name VARCHAR`,

		`CREATE TABLE IF NOT EXISTS event_assets (
			id SERIAL PRIMARY KEY,
			event_id INT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
			asset_id INT NOT NULL REFERENCES assets(id),
			quantity INT NOT NULL DEFAULT 1,
			reserved_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE(event_id, asset_id)
		)`,
		`ALTER TABLE event_assets ADD COLUMN IF NOT EXISTS quantity_reserved INT NOT NULL DEFAULT 1`,
		`ALTER TABLE event_assets ADD COLUMN IF NOT EXISTS reserved_at TIMESTAMPTZ DEFAULT NOW()`,
		`ALTER TABLE event_assets ADD COLUMN IF NOT EXISTS reserved_by VARCHAR`,
		`ALTER TABLE event_assets ADD COLUMN IF NOT EXISTS status VARCHAR DEFAULT 'reserved'`,
		`ALTER TABLE event_assets ADD COLUMN IF NOT EXISTS notes VARCHAR`,

		`CREATE TABLE IF NOT EXISTS event_asset_deployments (
			id SERIAL PRIMARY KEY,
			event_id INT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
			asset_id INT NOT NULL REFERENCES assets(id),
			space_id INT NOT NULL REFERENCES spaces(id),
			slot_date DATE NOT NULL,
			slot_label VARCHAR(100) NOT NULL DEFAULT 'All day',
			quantity INT NOT NULL DEFAULT 1,
			status VARCHAR(50) NOT NULL DEFAULT 'deployed',
			deployed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			deployed_by VARCHAR(255) DEFAULT '',
			returned_at TIMESTAMPTZ,
			returned_by VARCHAR(255) DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_deployments_lookup ON event_asset_deployments (asset_id, space_id, slot_date, slot_label, status)`,
		`CREATE INDEX IF NOT EXISTS idx_deployments_event ON event_asset_deployments (event_id, status)`,

		`ALTER TABLE event_asset_deployments ADD COLUMN IF NOT EXISTS returned_quantity INT`,
		`ALTER TABLE event_asset_deployments ADD COLUMN IF NOT EXISTS return_note TEXT DEFAULT ''`,

		// Normalize legacy task assignees and statuses
		`UPDATE tasks SET assigned_to = 'manager@pyramid.al' WHERE assigned_to = 'event_manager'`,
		`UPDATE tasks SET assigned_to = 'staff@pyramid.al' WHERE assigned_to = 'inventory_staff'`,
		`UPDATE tasks SET status = 'pending' WHERE status = 'todo'`,

		// Task attribution and per-event enforcement
		`DELETE FROM tasks WHERE event_id IS NULL`,
		`ALTER TABLE tasks ADD COLUMN IF NOT EXISTS created_by VARCHAR(255) DEFAULT ''`,
		`ALTER TABLE tasks ADD COLUMN IF NOT EXISTS completed_by VARCHAR(255)`,
		`ALTER TABLE tasks ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ`,
		`UPDATE tasks SET created_by = 'system' WHERE created_by IS NULL OR created_by = ''`,
		`DO $$ BEGIN
			IF EXISTS (SELECT FROM pg_constraint WHERE conname = 'tasks_event_id_fkey') THEN
				ALTER TABLE tasks DROP CONSTRAINT tasks_event_id_fkey;
			END IF;
			ALTER TABLE tasks ADD CONSTRAINT tasks_event_id_fkey
				FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE;
		END $$`,
		`ALTER TABLE tasks ALTER COLUMN event_id SET NOT NULL`,

		`CREATE TABLE IF NOT EXISTS task_comments (
			id         SERIAL PRIMARY KEY,
			task_id    INT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
			user_id    INT,
			user_email VARCHAR(255) NOT NULL,
			body       TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS task_attachments (
			id          SERIAL PRIMARY KEY,
			task_id     INT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
			name        VARCHAR(255) NOT NULL,
			url         TEXT NOT NULL,
			mime_type   VARCHAR(100) DEFAULT '',
			uploaded_by VARCHAR(255) NOT NULL,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS task_activity (
			id         SERIAL PRIMARY KEY,
			task_id    INT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
			user_email VARCHAR(255) NOT NULL,
			action     VARCHAR(100) NOT NULL,
			details    JSONB DEFAULT '{}',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_task_comments_task ON task_comments (task_id)`,
		`CREATE INDEX IF NOT EXISTS idx_task_attachments_task ON task_attachments (task_id)`,
		`CREATE INDEX IF NOT EXISTS idx_task_activity_task ON task_activity (task_id)`,
	}

	for _, q := range queries {
		if _, err := pool.Exec(context.Background(), q); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	return nil
}

func Seed(pool *pgxpool.Pool) error {
	ctx := context.Background()

	var count int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	if count == 0 {
		users := []struct{ email, password, name, role, phone, company string; initials string }{
			{"admin@pyramid.al", "admin123", "Admin User", "admin", "", "", "AU"},
			{"manager@pyramid.al", "manager123", "Event Manager", "event_manager", "", "", "EM"},
			{"staff@pyramid.al", "staff123", "Inventory Staff", "inventory_staff", "", "", "IS"},
			{"john@example.com", "customer123", "John Doe", "customer", "+355 69 111 2222", "Doe Enterprises", "JD"},
			{"jane@example.com", "customer123", "Jane Smith", "customer", "+355 69 333 4444", "Smith & Co", "JS"},
			{"bob@example.com", "customer123", "Bob Wilson", "customer", "+355 69 555 6666", "Wilson Events", "BW"},
		}
		for _, u := range users {
			hash, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
			if err != nil {
				return fmt.Errorf("failed to hash password: %w", err)
			}
			_, err = pool.Exec(ctx,
				`INSERT INTO users (email, password, name, role, phone, company, avatar_initials) VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT DO NOTHING`,
				u.email, string(hash), u.name, u.role, u.phone, u.company, u.initials)
			if err != nil {
				return fmt.Errorf("failed to seed user %s: %w", u.email, err)
			}
		}
		log.Println("Seeded 6 users (3 staff + 3 customers)")
	}

	log.Println("For full demo data run: go run ./cmd/seed -force  (or ./scripts/reseed.sh)")
	return nil
}
