package config

// Config structs for app/kafka/temporal/server settings with YAML tags.
import (
	"os"

	"gopkg.in/yaml.v3"
)

type ServerConfig struct {
	GRPCPort int `yaml:"grpc_port"`
	HTTPPort int `yaml:"http_port"`
}

type DBConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Name     string `yaml:"name"`
}

type RegistryConfig struct {
	Provider string `yaml:"provider"`
	Address  string `yaml:"address"`
}

type AppConfig struct {
	Server   ServerConfig   `yaml:"server"`
	DB       DBConfig       `yaml:"db"`
	Registry RegistryConfig `yaml:"registry"`
}

type KafkaConfig struct {
	Brokers       []string `yaml:"brokers"`
	ConsumerGroup string   `yaml:"consumer_group"`
	Topics        struct {
		TaskStarted   string `yaml:"task_started"`
		TaskCompleted string `yaml:"task_completed"`
		DeadLetter    string `yaml:"dead_letter"`
	} `yaml:"topics"`
}

type TemporalConfig struct {
	Address   string `yaml:"address"`
	Namespace string `yaml:"namespace"`
	TaskQueue string `yaml:"task_queue"`
}

func LoadAppConfig(path string) (AppConfig, error) {
	var cfg AppConfig
	if err := loadYAML(path, &cfg); err != nil {
		return AppConfig{}, err
	}
	return cfg, nil
}

func LoadKafkaConfig(path string) (KafkaConfig, error) {
	var cfg KafkaConfig
	if err := loadYAML(path, &cfg); err != nil {
		return KafkaConfig{}, err
	}
	return cfg, nil
}

func LoadTemporalConfig(path string) (TemporalConfig, error) {
	var cfg TemporalConfig
	if err := loadYAML(path, &cfg); err != nil {
		return TemporalConfig{}, err
	}
	return cfg, nil
}

func loadYAML(path string, out any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, out)
}


