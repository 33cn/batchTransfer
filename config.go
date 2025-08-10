package main

import (
	"os"

	"gopkg.in/yaml.v2"
)

// Config 配置结构体
type Config struct {
	BTY BTYConfig `yaml:"bty"`
	CSV CSVConfig `yaml:"csv"`
	Log LogConfig `yaml:"log"`
}

// BTYConfig BTY链配置
type BTYConfig struct {
	RPCURL              string  `yaml:"rpc_url"`
	HotWalletPrivateKey string  `yaml:"hot_wallet_private_key"`
	AddressID           int     `yaml:"address_id"` // 1是1x地址签名，2是ETH的0x格式地址签名
	Fee                 float64 `yaml:"fee"`
	TransferInterval    int     `yaml:"transfer_interval"`
	MaxConcurrent       int     `yaml:"max_concurrent"`
}

// CSVConfig CSV文件配置
type CSVConfig struct {
	FilePath            string `yaml:"file_path"`
	Encoding            string `yaml:"encoding"`
	HasHeader           bool   `yaml:"has_header"`
	AllowMixedAddresses bool   `yaml:"allow_mixed_addresses"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level   string `yaml:"level"`
	File    string `yaml:"file"`
	Console bool   `yaml:"console"`
}

// LoadConfig 加载配置文件
func LoadConfig(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}
