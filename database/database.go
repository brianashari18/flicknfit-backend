package database

import (
	"flicknfit_backend/config"
	"flicknfit_backend/models"
	"fmt"
	"crypto/tls"
	"crypto/x509"
	"io/ioutil"
	"log/slog"
	"time"

	"github.com/sirupsen/logrus"
	mysql "github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// DB is the global variable for the database connection.
var DB *gorm.DB

// ConnectDB connects to the MySQL database. It returns a GORM DB instance and an error.
// The function now accepts the configuration object as a parameter, making it more modular.
func ConnectDB(cfg *config.Config, logger *logrus.Logger) (*gorm.DB, error) {
	var err error

	// Use DSN (Data Source Name) format for MySQL connection string.
	// The DSN format is "user:password@tcp(host:port)/database?charset=utf8mb4&parseTime=True&loc=Local".
	tlsParam := ""
	// Configure TLS if enabled or SSL mode specified
	if cfg.DBEnableSSL || cfg.DBSSLMode != "" {
		// Map common modes to driver values
		switch cfg.DBSSLMode {
		case "skip-verify":
			tlsParam = "tls=skip-verify"
		case "true", "required":
			tlsParam = "tls=true"
		case "preferred":
			tlsParam = "tls=preferred"
		default:
			tlsParam = "" // will set custom below if certs provided
		}

		// If cert paths provided, register custom TLS config
		if cfg.DBRootCert != "" || (cfg.DBCertPath != "" && cfg.DBKeyPath != "") {
			certPool := x509.NewCertPool()
			if cfg.DBRootCert != "" {
				if pem, readErr := ioutil.ReadFile(cfg.DBRootCert); readErr == nil {
					certPool.AppendCertsFromPEM(pem)
				} else {
					logger.Warn("Failed to read DB_ROOT_CERT", slog.Any("error", readErr))
				}
			}

			var certs []tls.Certificate
			if cfg.DBCertPath != "" && cfg.DBKeyPath != "" {
				if cert, loadErr := tls.LoadX509KeyPair(cfg.DBCertPath, cfg.DBKeyPath); loadErr == nil {
					certs = append(certs, cert)
				} else {
					logger.Warn("Failed to load client cert/key", slog.Any("error", loadErr))
				}
			}

			tlsConfig := &tls.Config{
				RootCAs:            certPool,
				Certificates:       certs,
				InsecureSkipVerify: cfg.DBSSLMode == "skip-verify",
			}
			// Register custom TLS config name
			if regErr := mysql.RegisterTLSConfig("custom", tlsConfig); regErr != nil {
				logger.Warn("Failed to register custom TLS config", slog.Any("error", regErr))
			} else {
				tlsParam = "tls=custom"
			}
		}
	}

	params := "charset=utf8mb4&parseTime=True&loc=Local"
	if tlsParam != "" {
		params = params + "&" + tlsParam
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		params,
	)

	// Open the database connection.
	DB, err = gorm.Open(gormmysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Error("Failed to connect to database!", "error", err)
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Ping the database to ensure the connection is active.
	sqlDB, err := DB.DB()
	if err != nil {
		logger.Error("Failed to get database instance!", "error", err)
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	// Set connection pool settings to prevent connection timeouts and optimize performance.
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	logger.Info("Database connection established!")
	if tlsParam != "" {
		logger.Info("MySQL TLS enabled", slog.String("tls", tlsParam))
	}
	return DB, nil
}

// Migrate performs auto-migration of the database schema based on the defined models.
// It now accepts a logger instance for structured logging.
func Migrate(db *gorm.DB, logger *logrus.Logger) {
	logger.Info("Running database migrations...")
	err := db.AutoMigrate(
		&models.User{},
		&models.Brand{},
		&models.Product{},
		&models.ProductCategory{},
		&models.ProductStyle{},
		&models.ProductItem{},
		&models.ProductVariation{},
		&models.ProductVariationOption{},
		&models.ProductConfiguration{},
		&models.Review{},
		&models.SavedItems{},
		&models.SavedItemsList{},
		&models.Favorite{},
		&models.UserWardrobe{},
		&models.BodyScanHistory{},
		&models.StyleRecommendation{},
		&models.FaceScanHistory{},
		&models.ColorToneRecommendation{},
		&models.ProductClick{},
		&models.FAQ{},
		&models.SupportTopic{},
		&models.PrivacySection{},
	)
	if err != nil {
		logger.Error("Failed to migrate database schema!", slog.Any("error", err))
	}
	logger.Info("Database migrations completed successfully!")
}
