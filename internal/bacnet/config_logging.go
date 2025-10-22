package bacnet

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LogLevel represents the log level
type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// Logger represents a structured logger
type Logger struct {
	level  LogLevel
	logger *log.Logger
	file   *os.File
}

// NewLogger creates a new logger
func NewLogger(level LogLevel, logFile string) (*Logger, error) {
	var writer io.Writer = os.Stdout

	if logFile != "" {
		// Create log directory if it doesn't exist
		dir := filepath.Dir(logFile)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create log directory: %v", err)
		}

		// Open log file
		file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %v", err)
		}

		writer = file
	}

	logger := log.New(writer, "", log.LstdFlags)

	return &Logger{
		level:  level,
		logger: logger,
		file:   nil,
	}, nil
}

// Debug logs a debug message
func (l *Logger) Debug(format string, args ...interface{}) {
	if l.level <= LogLevelDebug {
		l.logger.Printf("[DEBUG] "+format, args...)
	}
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	if l.level <= LogLevelInfo {
		l.logger.Printf("[INFO] "+format, args...)
	}
}

// Warn logs a warning message
func (l *Logger) Warn(format string, args ...interface{}) {
	if l.level <= LogLevelWarn {
		l.logger.Printf("[WARN] "+format, args...)
	}
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	if l.level <= LogLevelError {
		l.logger.Printf("[ERROR] "+format, args...)
	}
}

// Close closes the logger
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// LogEntry represents a structured log entry
type LogEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

// StructuredLogger represents a structured logger
type StructuredLogger struct {
	level  LogLevel
	logger *log.Logger
	file   *os.File
}

// NewStructuredLogger creates a new structured logger
func NewStructuredLogger(level LogLevel, logFile string) (*StructuredLogger, error) {
	var writer io.Writer = os.Stdout

	if logFile != "" {
		// Create log directory if it doesn't exist
		dir := filepath.Dir(logFile)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create log directory: %v", err)
		}

		// Open log file
		file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %v", err)
		}

		writer = file
	}

	logger := log.New(writer, "", 0) // No timestamp prefix, we'll add it ourselves

	return &StructuredLogger{
		level:  level,
		logger: logger,
		file:   nil,
	}, nil
}

// Log logs a structured message
func (sl *StructuredLogger) Log(level LogLevel, message string, fields map[string]interface{}) {
	if sl.level <= level {
		levelStr := "DEBUG"
		switch level {
		case LogLevelInfo:
			levelStr = "INFO"
		case LogLevelWarn:
			levelStr = "WARN"
		case LogLevelError:
			levelStr = "ERROR"
		}

		entry := LogEntry{
			Timestamp: time.Now(),
			Level:     levelStr,
			Message:   message,
			Fields:    fields,
		}

		data, err := json.Marshal(entry)
		if err != nil {
			sl.logger.Printf("Failed to marshal log entry: %v", err)
			return
		}

		sl.logger.Println(string(data))
	}
}

// Debug logs a debug message
func (sl *StructuredLogger) Debug(message string, fields map[string]interface{}) {
	sl.Log(LogLevelDebug, message, fields)
}

// Info logs an info message
func (sl *StructuredLogger) Info(message string, fields map[string]interface{}) {
	sl.Log(LogLevelInfo, message, fields)
}

// Warn logs a warning message
func (sl *StructuredLogger) Warn(message string, fields map[string]interface{}) {
	sl.Log(LogLevelWarn, message, fields)
}

// Error logs an error message
func (sl *StructuredLogger) Error(message string, fields map[string]interface{}) {
	sl.Log(LogLevelError, message, fields)
}

// Close closes the logger
func (sl *StructuredLogger) Close() error {
	if sl.file != nil {
		return sl.file.Close()
	}
	return nil
}

// Config represents the server configuration
type Config struct {
	DeviceID   uint32         `json:"device_id"`
	DeviceName string         `json:"device_name"`
	Port       int            `json:"port"`
	Interface  string         `json:"interface"`
	Scenario   string         `json:"scenario"`
	Verbose    bool           `json:"verbose"`
	LogLevel   string         `json:"log_level"`
	LogFile    string         `json:"log_file"`
	Objects    []ObjectConfig `json:"objects"`
}

// ObjectConfig represents an object configuration
type ObjectConfig struct {
	ObjectID     uint32                 `json:"object_id"`
	ObjectType   uint16                 `json:"object_type"`
	Name         string                 `json:"name"`
	Properties   map[string]interface{} `json:"properties"`
	COVEnabled   bool                   `json:"cov_enabled"`
	COVThreshold float32                `json:"cov_threshold"`
	ReadOnly     bool                   `json:"read_only"`
}

// ConfigManager manages server configuration
type ConfigManager struct {
	config *Config
	path   string
}

// NewConfigManager creates a new config manager
func NewConfigManager(configPath string) *ConfigManager {
	return &ConfigManager{
		config: &Config{},
		path:   configPath,
	}
}

// Load loads configuration from file
func (cm *ConfigManager) Load() error {
	data, err := os.ReadFile(cm.path)
	if err != nil {
		return fmt.Errorf("failed to read config file: %v", err)
	}

	if err := json.Unmarshal(data, cm.config); err != nil {
		return fmt.Errorf("failed to parse config file: %v", err)
	}

	return nil
}

// Save saves configuration to file
func (cm *ConfigManager) Save() error {
	data, err := json.MarshalIndent(cm.config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %v", err)
	}

	if err := os.WriteFile(cm.path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %v", err)
	}

	return nil
}

// GetConfig returns the current configuration
func (cm *ConfigManager) GetConfig() *Config {
	return cm.config
}

// SetConfig sets the configuration
func (cm *ConfigManager) SetConfig(config *Config) {
	cm.config = config
}

// Validate validates the configuration
func (cm *ConfigManager) Validate() error {
	errors := make([]string, 0)

	// Validate device ID
	if cm.config.DeviceID == 0 {
		errors = append(errors, "Device ID cannot be 0")
	}

	// Validate device name
	if cm.config.DeviceName == "" {
		errors = append(errors, "Device name cannot be empty")
	}

	// Validate port
	if cm.config.Port < 1 || cm.config.Port > 65535 {
		errors = append(errors, "Port must be between 1 and 65535")
	}

	// Validate scenario
	validScenarios := []string{"office", "warehouse", "home", "factory"}
	validScenario := false
	for _, s := range validScenarios {
		if cm.config.Scenario == s {
			validScenario = true
			break
		}
	}
	if !validScenario {
		errors = append(errors, fmt.Sprintf("Invalid scenario: %s (must be one of: %v)", cm.config.Scenario, validScenarios))
	}

	// Validate log level
	validLogLevels := []string{"debug", "info", "warn", "error"}
	validLogLevel := false
	for _, l := range validLogLevels {
		if cm.config.LogLevel == l {
			validLogLevel = true
			break
		}
	}
	if !validLogLevel {
		errors = append(errors, fmt.Sprintf("Invalid log level: %s (must be one of: %v)", cm.config.LogLevel, validLogLevels))
	}

	// Validate objects
	objectIDs := make(map[uint32]bool)
	for i, obj := range cm.config.Objects {
		// Check for duplicate object IDs
		if objectIDs[obj.ObjectID] {
			errors = append(errors, fmt.Sprintf("Duplicate object ID %d at index %d", obj.ObjectID, i))
		}
		objectIDs[obj.ObjectID] = true

		// Validate object ID
		if obj.ObjectID == 0 {
			errors = append(errors, fmt.Sprintf("Object ID cannot be 0 at index %d", i))
		}

		// Validate object type
		if obj.ObjectType > 127 {
			errors = append(errors, fmt.Sprintf("Object type %d is invalid at index %d (must be <= 127)", obj.ObjectType, i))
		}

		// Validate object name
		if obj.Name == "" {
			errors = append(errors, fmt.Sprintf("Object name cannot be empty at index %d", i))
		}

		// Validate COV threshold
		if obj.COVThreshold < 0 {
			errors = append(errors, fmt.Sprintf("COV threshold cannot be negative at index %d", i))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("configuration validation failed: %v", errors)
	}

	return nil
}

// GetLogLevel returns the log level
func (cm *ConfigManager) GetLogLevel() LogLevel {
	switch cm.config.LogLevel {
	case "debug":
		return LogLevelDebug
	case "info":
		return LogLevelInfo
	case "warn":
		return LogLevelWarn
	case "error":
		return LogLevelError
	default:
		return LogLevelInfo
	}
}

// MetricsCollector collects server metrics
type MetricsCollector struct {
	metrics map[string]interface{}
	mutex   sync.RWMutex
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		metrics: make(map[string]interface{}),
	}
}

// SetMetric sets a metric value
func (mc *MetricsCollector) SetMetric(key string, value interface{}) {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()
	mc.metrics[key] = value
}

// GetMetric gets a metric value
func (mc *MetricsCollector) GetMetric(key string) (interface{}, bool) {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()
	value, exists := mc.metrics[key]
	return value, exists
}

// GetMetrics returns all metrics
func (mc *MetricsCollector) GetMetrics() map[string]interface{} {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	metrics := make(map[string]interface{})
	for k, v := range mc.metrics {
		metrics[k] = v
	}
	return metrics
}

// IncrementMetric increments a numeric metric
func (mc *MetricsCollector) IncrementMetric(key string) {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	if value, exists := mc.metrics[key]; exists {
		if intVal, ok := value.(int); ok {
			mc.metrics[key] = intVal + 1
		} else if int64Val, ok := value.(int64); ok {
			mc.metrics[key] = int64Val + 1
		}
	} else {
		mc.metrics[key] = 1
	}
}

// HealthChecker checks server health
type HealthChecker struct {
	checks map[string]func() error
	mutex  sync.RWMutex
}

// NewHealthChecker creates a new health checker
func NewHealthChecker() *HealthChecker {
	return &HealthChecker{
		checks: make(map[string]func() error),
	}
}

// AddCheck adds a health check
func (hc *HealthChecker) AddCheck(name string, check func() error) {
	hc.mutex.Lock()
	defer hc.mutex.Unlock()
	hc.checks[name] = check
}

// CheckHealth checks all health checks
func (hc *HealthChecker) CheckHealth() map[string]error {
	hc.mutex.RLock()
	defer hc.mutex.RUnlock()

	results := make(map[string]error)
	for name, check := range hc.checks {
		results[name] = check()
	}
	return results
}

// IsHealthy checks if all health checks pass
func (hc *HealthChecker) IsHealthy() bool {
	results := hc.CheckHealth()
	for _, err := range results {
		if err != nil {
			return false
		}
	}
	return true
}
