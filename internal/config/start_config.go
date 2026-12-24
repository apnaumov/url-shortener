// Package config читает настройки сервиса из JSON-файла, аргументов командной строки и окружения с помощью viper.
package config

import (
	"crypto/rand"
	"flag"
	"fmt"
	"os"

	"github.com/spf13/cast"
	"github.com/spf13/viper"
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
	TrustedSubnet                 string
}

// Ключи viper совпадают с именами полей JSON-файла конфигурации.
const (
	keyServerAddress     = "server_address"
	keyBaseURL           = "base_url"
	keyFileStoragePath   = "file_storage_path"
	keyLogDirectory      = "log_directory"
	keyDatabaseDSN       = "database_dsn"
	keySecretKey         = "secret_key"
	keyEnableHTTPS       = "enable_https"
	keyTickTime          = "tick_time"
	keyBufferSize        = "buffer_size"
	keyMaxBatchSize      = "max_batch_size"
	keyWorkerPoolSize    = "worker_pool_size"
	keyMaxParallelInsert = "max_parallel_inserts_to_queue"
	keyAuditFile         = "audit_file"
	keyAuditURL          = "audit_url"
	keyTrustedSubnet     = "trusted_subnet"
)

// flagBindings связывает флаги командной строки, переменные окружения и ключи viper.
var flagBindings = []struct {
	flag, env, key string
}{
	{"a", "SERVER_ADDRESS", keyServerAddress},
	{"b", "BASE_URL", keyBaseURL},
	{"f", "FILE_STORAGE_PATH", keyFileStoragePath},
	{"l", "LOG_LOCATION_PATH", keyLogDirectory},
	{"d", "DATABASE_DSN", keyDatabaseDSN},
	{"k", "SHORTENER_SECRET_KEY", keySecretKey},
	{"s", "ENABLE_HTTPS", keyEnableHTTPS},
	{"t", "TRUSTED_SUBNET", keyTrustedSubnet},
	{"tick", "SHORTENER_TICK_TIME", keyTickTime},
	{"bufferSize", "SHORTENER_BUFFER_SIZE", keyBufferSize},
	{"maxBatchSize", "SHORTENER_MAX_BATCH_SIZE", keyMaxBatchSize},
	{"workerPoolSize", "SHORTENER_WORKER_POOL_SIZE", keyWorkerPoolSize},
	{"maxParallelInsertsToQueue", "SHORTENER_MAX_PARALLEL_INSERTS", keyMaxParallelInsert},
	{"audit-file", "AUDIT_FILE", keyAuditFile},
	{"audit-url", "AUDIT_URL", keyAuditURL},
}

// stdFlag адаптирует флаг стандартной библиотеки к интерфейсу viper.FlagValue,
// чтобы сохранить прежний формат флагов (например, -bufferSize с одним дефисом).
type stdFlag struct {
	f       *flag.Flag
	changed bool
}

func (s stdFlag) HasChanged() bool    { return s.changed }
func (s stdFlag) Name() string        { return s.f.Name }
func (s stdFlag) ValueString() string { return s.f.Value.String() }
func (s stdFlag) ValueType() string {
	switch s.f.Value.(flag.Getter).Get().(type) {
	case bool:
		return "bool"
	case int:
		return "int"
	case uint64:
		return "uint64"
	default:
		return "string"
	}
}

// InitConfig инициализирует настройки с помощью viper из JSON-файла, флагов командной строки
// и переменных окружения.
// Приоритет (от высшего к низшему): флаги, переменные окружения, файл конфигурации, значения по умолчанию.
func InitConfig() (Config, error) {
	v := viper.New()

	v.SetDefault(keyServerAddress, ":8080")
	v.SetDefault(keyBaseURL, "http://localhost:8080")
	v.SetDefault(keyTickTime, uint64(10))
	v.SetDefault(keyBufferSize, uint64(1024))
	v.SetDefault(keyMaxBatchSize, 512)
	v.SetDefault(keyWorkerPoolSize, uint64(20))
	v.SetDefault(keyMaxParallelInsert, uint64(20))

	configPathFlag := registerFlags()
	flag.Parse()
	configFilePath := *configPathFlag

	changed := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { changed[f.Name] = true })
	for _, b := range flagBindings {
		if err := v.BindFlagValue(b.key, stdFlag{f: flag.Lookup(b.flag), changed: changed[b.flag]}); err != nil {
			return Config{}, fmt.Errorf("can't bind flag %s: %w", b.flag, err)
		}
		if err := v.BindEnv(b.key, b.env); err != nil {
			return Config{}, fmt.Errorf("can't bind env %s: %w", b.env, err)
		}
	}

	if envPath, found := os.LookupEnv("CONFIG"); found {
		configFilePath = envPath
	}
	if configFilePath != "" {
		v.SetConfigFile(configFilePath)
		v.SetConfigType("json")
		if err := v.ReadInConfig(); err != nil {
			return Config{}, fmt.Errorf("can't read config file: %w", err)
		}
	}

	config, err := buildConfig(v)
	if err != nil {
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

// registerFlags объявляет флаги командной строки и возвращает указатель на путь к файлу конфигурации.
func registerFlags() *string {
	// Значения флагов читает viper через flag.Value, поэтому переменные-приёмники не нужны.
	flag.String("a", "", `Address to run server. Default: ":8080"`)
	flag.String("b", "", `Base address of the resulting shortened URL. Default: "http://localhost:8080"`)
	flag.String("f", "", `File path to storage file. Default: ""`)
	flag.String("l", "", `Log directory. Default puts messages to stdout`)
	flag.String("d", "", `Database connection string. Default: ""`)
	flag.String("k", "", `Secret key string. Default: ""`)
	flag.Uint64("tick", 0, "Tick time to fetch messages in seconds. Default : 10")
	flag.Uint64("bufferSize", 0, "Buffer size. Default: 1024")
	flag.Int("maxBatchSize", 0, "Max batch size to send messages. Default: 512")
	flag.Uint64("workerPoolSize", 0, "Worker pool size. Default: 20")
	flag.Uint64("maxParallelInsertsToQueue", 0, "Maximum parallel inserts to message queue. Default: 20")
	flag.String("audit-file", "", "Path to audit file's logs")
	flag.String("audit-url", "", "URL to audit service's message receiver")
	flag.Bool("s", false, "Enable https.")
	flag.String("t", "", "Trusted subnet for stats.")

	path := new(string)
	flag.StringVar(path, "c", "", "Path to JSON config file")
	flag.StringVar(path, "config", "", "Path to JSON config file")

	return path
}

// buildConfig преобразует значения viper в Config. Числа и булевы значения приводятся
// с проверкой, чтобы некорректное значение из окружения или файла давало ошибку.
func buildConfig(v *viper.Viper) (Config, error) {
	var err error
	u64 := func(key string) uint64 {
		n, e := cast.ToUint64E(v.Get(key))
		if e != nil && err == nil {
			err = fmt.Errorf("invalid value for %s: %w", key, e)
		}
		return n
	}

	config := Config{
		ServerListenAddr:   v.GetString(keyServerAddress),
		ServerBaseURL:      v.GetString(keyBaseURL),
		FileStoragePath:    v.GetString(keyFileStoragePath),
		LogDirectory:       v.GetString(keyLogDirectory),
		DBConnectionString: v.GetString(keyDatabaseDSN),
		SecretKey:          []byte(v.GetString(keySecretKey)),
		TrustedSubnet:      v.GetString(keyTrustedSubnet),
		PendingMessageProcessorParams: PendingMessageProcessorConfig{
			TickTime:                  u64(keyTickTime),
			BufferSize:                u64(keyBufferSize),
			WorkerPoolSize:            u64(keyWorkerPoolSize),
			MaxParallelInsertsToQueue: u64(keyMaxParallelInsert),
		},
		AuditServiceParams: AuditServiceConfig{
			FilePath: v.GetString(keyAuditFile),
			URL:      v.GetString(keyAuditURL),
		},
	}

	batch, e := cast.ToIntE(v.Get(keyMaxBatchSize))
	if e != nil && err == nil {
		err = fmt.Errorf("invalid value for %s: %w", keyMaxBatchSize, e)
	}
	config.PendingMessageProcessorParams.MaxBatchSize = batch

	https, e := cast.ToBoolE(v.Get(keyEnableHTTPS))
	if e != nil && err == nil {
		err = fmt.Errorf("invalid value for %s: %w", keyEnableHTTPS, e)
	}
	config.EnableHTTPS = https

	return config, err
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
