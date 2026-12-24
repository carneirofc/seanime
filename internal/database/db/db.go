package db

import (
	"fmt"
	"os"
	"path/filepath"
	"seanime/internal/database/models"
	"sync"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/rs/zerolog"
	"github.com/samber/mo"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type Database struct {
	gormdb           *gorm.DB
	Logger           *zerolog.Logger
	mediaFillersMu   sync.Mutex // guards CurrMediaFillers
	CurrMediaFillers mo.Option[map[int]*MediaFillerItem]
	cleanupManager   *CleanupManager
}

func (db *Database) Gorm() *gorm.DB {
	return db.gormdb
}

// createPrivateFile creates the database file readable by its owner only, since it holds
// account tokens and passwords. SQLite would create it with the default permissions, and
// gives its journal files the mode of the database. An existing file is left as it is.
func createPrivateFile(path string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if os.IsExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("db: failed to create database file: %w", err)
	}
	return file.Close()
}

func NewDatabase(appDataDir, dbName string, logger *zerolog.Logger) (*Database, error) {

	// Set the SQLite database path
	var sqlitePath string
	if os.Getenv("TEST_ENV") == "true" || appDataDir == "" {
		sqlitePath = ":memory:"
	} else {
		sqlitePath = filepath.Join(appDataDir, dbName+".db")
		if err := createPrivateFile(sqlitePath); err != nil {
			return nil, err
		}
	}

	// Connect to the SQLite database.
	//
	// This driver only reads settings from _pragma parameters and ignores the rest without an error.
	// The journal mode is therefore SQLite's default (a rollback journal, not WAL) and foreign keys
	// are not enforced.
	db, err := gorm.Open(sqlite.Open(sqlitePath+"?_pragma=busy_timeout(30000)"), &gorm.Config{
		Logger: gormlogger.New(
			logger,
			gormlogger.Config{
				SlowThreshold:             time.Second,
				LogLevel:                  gormlogger.Error,
				IgnoreRecordNotFoundError: true,
				// Log placeholders, not values. A failing query is logged with its SQL,
				// and the rows here hold the AniList access token, the media-player and
				// torrent-client passwords and the Nakama passwords - an error writing
				// any of them would otherwise print the credential into the log file
				// that issue reports bundle.
				ParameterizedQueries: true,
				Colorful:             true,
			},
		),
	})
	if err != nil {
		return nil, err
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxOpenConns(3)
	sqlDB.SetMaxIdleConns(2)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Migrate tables
	err = migrateTables(db)
	if err != nil {
		logger.Fatal().Err(err).Msg("db: Failed to perform auto migration")
		return nil, err
	}

	logger.Info().Str("name", fmt.Sprintf("%s.db", dbName)).Msg("db: Database instantiated")

	database := &Database{
		gormdb:           db,
		Logger:           logger,
		CurrMediaFillers: mo.None[map[int]*MediaFillerItem](),
	}

	// Initialize cleanup manager
	database.cleanupManager = NewCleanupManager(database.gormdb, database.Logger)

	return database, nil
}

// MigrateTables performs auto migration on the database
func migrateTables(db *gorm.DB) error {
	err := db.AutoMigrate(
		&models.LocalFiles{},
		&models.ShelvedLocalFiles{},
		&models.Settings{},
		&models.Account{},
		&models.Mal{},
		&models.ScanSummary{},
		&models.AutoSelectProfile{},
		&models.AutoDownloaderRule{},
		&models.AutoDownloaderProfile{},
		&models.AutoDownloaderItem{},
		&models.SilencedMediaEntry{},
		&models.Theme{},
		&models.PlaylistEntry{}, // Legacy playlists
		&models.Playlist{},
		&models.ChapterDownloadQueueItem{},
		&models.TorrentstreamSettings{},
		&models.TorrentstreamHistory{},
		&models.MediastreamSettings{},
		&models.MediaFiller{},
		&models.MangaMapping{},
		&models.OnlinestreamMapping{},
		&models.DebridSettings{},
		&models.DummyDebridSettings{},
		&models.DebridTorrentItem{},
		&models.DebridTransferHash{},
		&models.PluginData{},
		&models.CustomSourceCollection{},
		&models.CustomSourceIdentifier{},
		&models.MediaMetadataParent{},
		&models.LocalTorrent{},
		//&models.MangaChapterContainer{},
		// OAuth 2.0
		&models.OAuthClient{},
		&models.OAuthAuthCode{},
		&models.OAuthAccessToken{},
		// OIDC login sessions
		&models.ServerSession{},
	)
	if err != nil {

		return err
	}

	return nil
}

// RunDatabaseCleanup runs all database cleanup operations
func (db *Database) RunDatabaseCleanup() {
	db.cleanupManager.RunAllCleanupOperations()
}
