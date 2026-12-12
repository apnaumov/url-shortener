// Package config читает настройки сервиса из аргументов командной строки и окружения.
package config

import (
	"crypto/rand"
	"flag"
	"fmt"
	"os"
	"strconv"
)

// PendingMessageProcessorConfig определяет настройки для механизма отложенной обработки сообщений.
type PendingMessageProcessorConfig struct {
	TickTime                  uint64
	BufferSize                uint64
	MaxBatchSize              int
	WorkerPoolSize            uint64
	MaxParallelInsertsToQueue uint64
}

// AuditServiceConfig определяет настройки для сервиса аудита
type AuditServiceConfig struct {
	FilePath string
	URL      string
}

// Config определяет настройки для всего сервиса
type Config struct {
	ServerListenAddr              string
	ServerBaseURL                 string
	FileStoragePath               string
	LogDirectory                  string
	DBConnectionString            string
	SecretKey                     []byte
	PendingMessageProcessorParams PendingMessageProcessorConfig
	AuditServiceParams            AuditServiceConfig
	EnableHTTPS                   bool
}

// InitConfig инициализирует настройки из аргументов командной строки и переменных окружения.
// Переменные окружения имеют приоритет над аргументами командной строки.
func InitConfig() (Config, error) {
	config := Config{}

	setConfigFromArgs(&config)
	if err := setConfigFromEnv(&config); err != nil {
		return Config{}, err
	}

	if len(config.SecretKey) == 0 {
		secretKey, err := generateSecretKey(32)
		if err != nil {
			return Config{}, fmt.Errorf("can't generate secret key: %w", err)
		}
		config.SecretKey = secretKey
	}

	return config, nil
}

// setConfigFromArgs заполняет config из флагов командной строки.
func setConfigFromArgs(config *Config) {
	const defaultListen = ":8080"
	const defaultURL = "http://localhost:8080"
	const defaultFileStoragePath = ""
	const defaultLogDirectory = ""
	const defaultDBConnection = ""

	secretKey := ""

	flag.StringVar(&config.ServerListenAddr, "a", defaultListen, `Address to run server. Default: ":8080"`)
	flag.StringVar(&config.ServerBaseURL, "b", defaultURL, `Base address of the resulting shortened URL. Default: "http://localhost:8080"`)
	flag.StringVar(&config.FileStoragePath, "f", defaultFileStoragePath, `File path to storage file. Default: ""`)
	flag.StringVar(&config.LogDirectory, "l", defaultLogDirectory, `Log directory. Default puts messages to stdout`)
	flag.StringVar(&config.DBConnectionString, "d", defaultDBConnection, `Database connection string. Default: ""`)
	flag.StringVar(&secretKey, "k", "", `Secret key string. Default: ""`)
	flag.Uint64Var(&config.PendingMessageProcessorParams.TickTime, "tick", 10, "Tick time to fetch messages in seconds. Default : 10")
	flag.Uint64Var(&config.PendingMessageProcessorParams.BufferSize, "bufferSize", 1024, "Buffer size. Default: 1024")
	flag.IntVar(&config.PendingMessageProcessorParams.MaxBatchSize, "maxBatchSize", 512, "Max batch size to send messages. Default: 512")
	flag.Uint64Var(&config.PendingMessageProcessorParams.WorkerPoolSize, "workerPoolSize", 20, "Worker pool size. Default: 20")
	flag.Uint64Var(&config.PendingMessageProcessorParams.MaxParallelInsertsToQueue, "maxParallelInsertsToQueue", 20, "Maximum parallel inserts to message queue. Default: 20")
	flag.StringVar(&config.AuditServiceParams.FilePath, "audit-file", "", "Path to audit file's logs")
	flag.StringVar(&config.AuditServiceParams.URL, "audit-url", "", "URL to audit service's message receiver")
	flag.BoolVar(&config.EnableHTTPS, "s", false, "Enable https.")
	flag.Parse()

	config.SecretKey = []byte(secretKey)
}

// setConfigFromEnv перезаписывает config значениями переменных окружения.
func setConfigFromEnv(config *Config) error {
	if listenAddr, found := os.LookupEnv("SERVER_ADDRESS"); found {
		config.ServerListenAddr = listenAddr
	}

	if URLAddr, found := os.LookupEnv("BASE_URL"); found {
		config.ServerBaseURL = URLAddr
	}

	if storageFilePath, found := os.LookupEnv("FILE_STORAGE_PATH"); found {
		config.FileStoragePath = storageFilePath
	}

	if logDirectory, found := os.LookupEnv("LOG_LOCATION_PATH"); found {
		config.LogDirectory = logDirectory
	}

	if dbConnectionString, found := os.LookupEnv("DATABASE_DSN"); found {
		config.DBConnectionString = dbConnectionString
	}

	if secretKeyString, found := os.LookupEnv("SHORTENER_SECRET_KEY"); found {
		config.SecretKey = []byte(secretKeyString)
	}

	if tickTimeString, found := os.LookupEnv("SHORTENER_TICK_TIME"); found {
		u64, err := strconv.ParseUint(tickTimeString, 10, 64)
		if err != nil {
			return err
		}
		config.PendingMessageProcessorParams.TickTime = u64
	}

	if bufferSizeString, found := os.LookupEnv("SHORTENER_BUFFER_SIZE"); found {
		u64, err := strconv.ParseUint(bufferSizeString, 10, 64)
		if err != nil {
			return err
		}
		config.PendingMessageProcessorParams.BufferSize = u64
	}

	if maxBatchString, found := os.LookupEnv("SHORTENER_MAX_BATCH_SIZE"); found {
		i, err := strconv.Atoi(maxBatchString)
		if err != nil {
			return err
		}
		config.PendingMessageProcessorParams.MaxBatchSize = i
	}

	if workerPoolSizeString, found := os.LookupEnv("SHORTENER_WORKER_POOL_SIZE"); found {
		u64, err := strconv.ParseUint(workerPoolSizeString, 10, 64)
		if err != nil {
			return err
		}
		config.PendingMessageProcessorParams.WorkerPoolSize = u64
	}

	if maxParallelInsertsString, found := os.LookupEnv("SHORTENER_MAX_PARALLEL_INSERTS"); found {
		u64, err := strconv.ParseUint(maxParallelInsertsString, 10, 64)
		if err != nil {
			return err
		}
		config.PendingMessageProcessorParams.MaxParallelInsertsToQueue = u64
	}

	if auditFilePath, found := os.LookupEnv("AUDIT_FILE"); found {
		config.AuditServiceParams.FilePath = auditFilePath
	}

	if auditURL, found := os.LookupEnv("AUDIT_URL"); found {
		config.AuditServiceParams.URL = auditURL
	}

	if enableHTTPSString, found := os.LookupEnv("ENABLE_HTTPS"); found {
		b, err := strconv.ParseBool(enableHTTPSString)
		if err != nil {
			return err
		}
		config.EnableHTTPS = b
	}

	return nil
}

// generateSecretKey возвращает size случайных байт.
func generateSecretKey(size int) ([]byte, error) {
	b := make([]byte, size)
	_, err := rand.Read(b)
	if err != nil {
		return nil, err
	}

	return b, nil
}
