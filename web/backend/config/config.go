package config

import "time"

type Config struct {
	Backend BackendIE `yaml:"backend" valid:"required"`
	Logger  LoggerIE  `yaml:"logger" valid:"required"`
}

type BackendIE struct {
	Username string `yaml:"username" valid:"required"`
	Password string `yaml:"password" valid:"required"`

	Port int `yaml:"port" valid:"required"`

	JWT JWTIE `yaml:"jwt" valid:"required"`

	Db DbIE `yaml:"db" valid:"required"`

	FrontendFilePath string `yaml:"frontendFilePath" valid:"required"`

	Market MarketIE `yaml:"market" valid:"required"`

	History HistoryIE `yaml:"history" valid:"required"`
}

type JWTIE struct {
	Secret    string        `yaml:"secret" valid:"required"`
	ExpiresIn time.Duration `yaml:"expiresIn" valid:"required"`
}

type DbIE struct {
	Type string `yaml:"type" valid:"required"`
	Path string `yaml:"path"`
}

// MarketIE configures the TWSE quote fetcher, a Python script embedded in the binary.
type MarketIE struct {
	Python   string        `yaml:"python" valid:"required"`
	Timeout  time.Duration `yaml:"timeout" valid:"required"`
	CacheTTL time.Duration `yaml:"cacheTTL" valid:"required"`
}

// HistoryIE configures the background download of daily closes for the whole
// market, which the strategies and recommendations run on.
type HistoryIE struct {
	Days         int           `yaml:"days" valid:"required"`         // calendar days to keep
	SyncInterval time.Duration `yaml:"syncInterval" valid:"required"` // between checks for new days
	Pause        time.Duration `yaml:"pause" valid:"required"`        // between two fetched days
}

type LoggerIE struct {
	Level string `yaml:"level" valid:"required"`
}
