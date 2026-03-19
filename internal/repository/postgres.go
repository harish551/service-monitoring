package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/harish551/service-monitoring/internal/models"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(dsn string) (*PostgresRepository, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	return &PostgresRepository{db: db}, db.Ping()
}

func (r *PostgresRepository) Migrate() error {
	stmts := []string{
		`create table if not exists users (
			id text primary key,
			email text unique not null,
			password_hash text not null,
			created_at timestamptz not null default now()
		)`,
		`create table if not exists files (
			id text primary key,
			user_id text,
			file_name text not null,
			mime_type text not null,
			size_bytes bigint not null,
			storage_path text not null,
			width integer default 0,
			height integer default 0,
			checksum text default '',
			metadata jsonb not null default '{}'::jsonb,
			created_at timestamptz not null default now()
		)`,
		`create table if not exists thumbnails (
			file_id text not null,
			size text not null,
			path text not null,
			created_at timestamptz not null default now(),
			primary key (file_id, size)
		)`,
		`create index if not exists idx_files_created_at on files(created_at desc)`,
		`create index if not exists idx_files_user_id on files(user_id)`,
	}
	for _, stmt := range stmts {
		if _, err := r.db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresRepository) CreateUser(email, passwordHash string) (models.User, error) {
	user := models.User{ID: uuid.NewString(), Email: email, PasswordHash: passwordHash}
	err := r.db.QueryRow(`insert into users(id,email,password_hash) values ($1,$2,$3) returning created_at`, user.ID, user.Email, user.PasswordHash).Scan(&user.CreatedAt)
	return user, err
}

func (r *PostgresRepository) GetUserByEmail(email string) (models.User, error) {
	var user models.User
	err := r.db.QueryRow(`select id,email,password_hash,created_at from users where email=$1`, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	return user, err
}

func (r *PostgresRepository) CreateFile(file models.FileRecord) error {
	meta, _ := json.Marshal(file.Metadata)
	_, err := r.db.Exec(`insert into files(id,user_id,file_name,mime_type,size_bytes,storage_path,width,height,checksum,metadata,created_at) values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, file.ID, nullable(file.UserID), file.FileName, file.MimeType, file.SizeBytes, file.StoragePath, file.Width, file.Height, file.Checksum, meta, file.CreatedAt)
	return err
}

func (r *PostgresRepository) GetFile(id string) (models.FileRecord, error) {
	var f models.FileRecord
	var meta []byte
	var userID sql.NullString
	err := r.db.QueryRow(`select id,user_id,file_name,mime_type,size_bytes,storage_path,width,height,checksum,metadata,created_at from files where id=$1`, id).Scan(&f.ID, &userID, &f.FileName, &f.MimeType, &f.SizeBytes, &f.StoragePath, &f.Width, &f.Height, &f.Checksum, &meta, &f.CreatedAt)
	if err != nil {
		return f, err
	}
	if userID.Valid {
		f.UserID = userID.String
	}
	_ = json.Unmarshal(meta, &f.Metadata)
	f.Thumbnails, _ = r.ListThumbnails(id)
	return f, nil
}

func (r *PostgresRepository) GetFileForUser(id, userID string) (models.FileRecord, error) {
	f, err := r.GetFile(id)
	if err != nil {
		return f, err
	}
	if f.UserID != userID {
		return models.FileRecord{}, ErrNotFound
	}
	return f, nil
}

func (r *PostgresRepository) ListFiles() ([]models.FileRecord, error) {
	rows, err := r.db.Query(`select id from files order by created_at desc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.FileRecord
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		f, err := r.GetFile(id)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) ListFilesByUser(userID string) ([]models.FileRecord, error) {
	rows, err := r.db.Query(`select id from files where user_id=$1 order by created_at desc`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.FileRecord
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		f, err := r.GetFile(id)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) UpdateFileMetadata(id string, width, height int, checksum string, metadata map[string]string) error {
	meta, _ := json.Marshal(metadata)
	_, err := r.db.Exec(`update files set width=$2,height=$3,checksum=$4,metadata=$5 where id=$1`, id, width, height, checksum, meta)
	return err
}

func (r *PostgresRepository) UpsertThumbnail(fileID, size, path string) error {
	_, err := r.db.Exec(`insert into thumbnails(file_id,size,path) values ($1,$2,$3) on conflict (file_id,size) do update set path=excluded.path`, fileID, size, path)
	return err
}

func (r *PostgresRepository) ListThumbnails(fileID string) (map[string]string, error) {
	rows, err := r.db.Query(`select size,path from thumbnails where file_id=$1`, fileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var size, path string
		if err := rows.Scan(&size, &path); err != nil {
			return nil, err
		}
		out[size] = path
	}
	return out, rows.Err()
}

func (r *PostgresRepository) ListThumbnailsForUser(fileID, userID string) (map[string]string, error) {
	if _, err := r.GetFileForUser(fileID, userID); err != nil {
		return nil, err
	}
	return r.ListThumbnails(fileID)
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

var ErrNotFound = errors.New("not found")

func IsNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || errors.Is(err, ErrNotFound)
}

func (r *PostgresRepository) Close(ctx context.Context) error {
	ch := make(chan error, 1)
	go func() { ch <- r.db.Close() }()
	select {
	case err := <-ch:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
