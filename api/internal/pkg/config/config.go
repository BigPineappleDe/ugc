package config

import (
	"fmt"
	"os"
	"sync"

	"gopkg.in/yaml.v3"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/7/28 21:02
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action:
 *
 */

type AppConfig struct {
	Proxy  string        `yaml:"proxy"`
	Server ServerConfig  `yaml:"server"`
	MySQL  []MySQLConfig `yaml:"mysql"`
	Google GoogleConfig  `yaml:"google"`
	Aws    AwsConfig     `yaml:"aws"`
	Redis  []RedisConfig `yaml:"redis"`
}

type ServerConfig struct {
	Name        string `yaml:"name"`
	Addr        string `yaml:"addr"`
	Mode        string `yaml:"mode"`
	CrossDomain bool   `yaml:"cross_domain"`
}

type MySQLConfig struct {
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	User            string `yaml:"user"`
	Password        string `yaml:"password"`
	DBName          string `yaml:"dbname"`
	KeyName         string `yaml:"key_name"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime"` // 单位秒
}

type RedisConfig struct {
	Host    string `yaml:"host"`
	Port    int    `yaml:"port"`
	DBName  int    `yaml:"dbname"`
	KeyName string `yaml:"key_name"`
}

type GoogleConfig struct {
	ProjectId       string `yaml:"project_id"`
	ClientID        string `yaml:"client_id"`
	ClientSecret    string `yaml:"client_secret"`
	RedirectURL     string `yaml:"redirect_url"`
	UserInfoURL     string `yaml:"user_info_url"`
	EmailDomain     string `yaml:"email_domain"`
	EmailDomainCode string `yaml:"email_domain_code"`
}

type AwsConfig struct {
	IamUsername   string `yaml:"iam_username"`
	SmtpHost      string `yaml:"smtp_host"`
	SmtpUsername  string `yaml:"smtp_username"`
	SmtpPassword  string `yaml:"smtp_password"`
	SmtpPassword2 string `yaml:"smtp_password2"`
	Region        string `yaml:"region"`
	FromEmail     string `yaml:"from_email"`
}

var (
	confInstance *AppConfig
	once         sync.Once
	mutex        sync.RWMutex
)

// GetConfig 使用单例模式获取配置实例
func GetConfig() *AppConfig {
	once.Do(func() {
		if err := initConfig(); err != nil {
			panic(fmt.Errorf("failed to initialize config: %w", err))
		}
	})
	return confInstance
}

// GetProxy 安全地获取代理配置
func GetProxy() string {
	mutex.RLock()
	defer mutex.RUnlock()
	if confInstance != nil {
		return confInstance.Proxy
	}
	return ""
}

func initConfig() error {
	data, err := os.ReadFile("configs/config.yaml")
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}
	conf := new(AppConfig)
	if err := yaml.Unmarshal(data, conf); err != nil {
		return fmt.Errorf("failed to unmarshal yaml: %w", err)
	}
	confInstance = conf
	return nil
}
