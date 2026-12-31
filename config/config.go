package config

import "github.com/spf13/viper"

type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Databases DatabasesConfig `mapstructure:"databases"`
	JWT       JWTConfig       `mapstructure:"jwt"`
}

type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type DatabasesConfig struct {
	MySQL MySQLConfig `mapstructure:"mysql"`
}

type MySQLConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Username     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	Database     string `mapstructure:"database"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

type JWTConfig struct {
	Secret string `mapstructure:"secret"`
	Expire int    `mapstructure:"expire"`
}

func LoadConfig() (*Config, error) {
	// 1. 设置配置文件名称
	viper.SetConfigName("config")
	// 2. 设置配置文件类型
	viper.SetConfigType("yaml")
	// 3. 设置配置文件路径
	viper.AddConfigPath("./config")
	// 4. 读取配置文件
	err := viper.ReadInConfig()
	// 5. 判断是否读取失败
	if err != nil {
		return nil, err
	}

	// 6. 创建 Config 结构体变量
	cfg := Config{}

	// 7. 将 Viper 配置映射到 Config 结构体
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	// 8. 返回配置结构体
	return &cfg, nil
}
