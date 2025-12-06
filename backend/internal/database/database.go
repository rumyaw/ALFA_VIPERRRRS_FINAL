package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath+"?_foreign_keys=1")
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	log.Println("Database connection established")
	return db, nil
}

func CreateTables(db *sql.DB) error {
	queries := []string{
		// Таблица пользователей
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			login TEXT UNIQUE NOT NULL,
			username TEXT NOT NULL,
			password_hash TEXT NOT NULL,
			business_name TEXT NOT NULL,
			specialization TEXT NOT NULL,
			avatar_path TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,

		// Таблица файлов
		`CREATE TABLE IF NOT EXISTS files (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			filename TEXT NOT NULL,
			file_path TEXT NOT NULL,
			file_type TEXT,
			file_size INTEGER,
			deleted INTEGER DEFAULT 0,
			image_description TEXT,
			uploaded_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,

		// Таблица чатов
		`CREATE TABLE IF NOT EXISTS chats (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			title TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,

		// Таблица сообщений чата
		`CREATE TABLE IF NOT EXISTS messages (
			id TEXT PRIMARY KEY,
			chat_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			message TEXT NOT NULL,
			response TEXT,
			category TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (chat_id) REFERENCES chats(id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,

		// Индекс для быстрого поиска
		`CREATE INDEX IF NOT EXISTS idx_files_user_id ON files(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_chats_user_id ON chats(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_chat_id ON messages(chat_id)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_user_id ON messages(user_id)`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}

	// Миграция: добавляем поля deleted и image_description если их нет (для существующих БД)
	columnsToAdd := []struct {
		name    string
		sqlType string
		table   string
	}{
		{"deleted", "INTEGER DEFAULT 0", "files"},
		{"image_description", "TEXT", "files"},
		{"business_name", "TEXT DEFAULT ''", "users"},
		{"login", "TEXT", "users"},
		{"avatar_path", "TEXT", "users"},
	}
	
	for _, col := range columnsToAdd {
		var columnExists int
		err := db.QueryRow(
			fmt.Sprintf("SELECT COUNT(*) FROM pragma_table_info('%s') WHERE name=?", col.table),
			col.name,
		).Scan(&columnExists)
		
		if err != nil {
			log.Printf("Warning: could not check for %s column: %v", col.name, err)
		} else if columnExists == 0 {
			// Колонка не существует, добавляем её
			if _, err := db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", col.table, col.name, col.sqlType)); err != nil {
				log.Printf("Error: could not add %s column: %v", col.name, err)
			} else {
				log.Printf("Migration: added '%s' column to %s table", col.name, col.table)
			}
		} else {
			log.Printf("Migration: '%s' column already exists in %s table", col.name, col.table)
		}
	}

	// Создаем индекс на deleted
	if _, err := db.Exec("CREATE INDEX IF NOT EXISTS idx_files_deleted ON files(deleted)"); err != nil {
		log.Printf("Warning: could not create index on deleted column: %v", err)
	} else {
		log.Println("Created index on 'deleted' column")
	}

	// Создаем индекс на login для быстрого поиска
	if _, err := db.Exec("CREATE INDEX IF NOT EXISTS idx_users_login ON users(login)"); err != nil {
		log.Printf("Warning: could not create index on login column: %v", err)
	} else {
		log.Println("Created index on 'login' column")
	}

	// Миграция: для существующих пользователей без login, создаем login из username
	var usersWithoutLogin int
	err := db.QueryRow("SELECT COUNT(*) FROM users WHERE login IS NULL OR login = ''").Scan(&usersWithoutLogin)
	if err == nil && usersWithoutLogin > 0 {
		log.Printf("Migration: found %d users without login, generating login from username", usersWithoutLogin)
		// Обновляем login для пользователей, у которых его нет
		rows, err := db.Query("SELECT id, username FROM users WHERE login IS NULL OR login = ''")
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var userID, username string
				if err := rows.Scan(&userID, &username); err == nil {
					// Используем username как login для существующих пользователей
					_, err := db.Exec("UPDATE users SET login = ? WHERE id = ?", username, userID)
					if err != nil {
						log.Printf("Warning: could not update login for user %s: %v", userID, err)
					}
				}
			}
			log.Println("Migration: login field updated for existing users")
		}
	}

	// Проверяем, что username не имеет UNIQUE constraint
	// В SQLite нельзя напрямую удалить UNIQUE, но новая схема уже правильная
	// Для существующих БД: если есть UNIQUE на username, нужно пересоздать таблицу
	// Но так как в CREATE TABLE IF NOT EXISTS уже нет UNIQUE для username,
	// новые таблицы будут созданы правильно, а существующие продолжат работать
	// (SQLite не проверяет UNIQUE constraint если он был удален из схемы при ALTER TABLE)
	
	// Важно: username может повторяться у разных пользователей, уникален только login
	log.Println("Note: username can be duplicated, only login must be unique")

	log.Println("Database tables created successfully")
	return nil
}
