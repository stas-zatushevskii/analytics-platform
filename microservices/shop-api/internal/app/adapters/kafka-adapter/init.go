package kafka_adapter

import (
	"fmt"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type Config struct {
	BootstrapServers       string `mapstructure:"bootstrap_servers"`
	Topic                  string `mapstructure:"topic"`
	Retries                int    `mapstructure:"retries"`
	Acks                   string `mapstructure:"acks"`
	SecurityProtocol       string `mapstructure:"security_protocol"`
	SASLMechanism          string `mapstructure:"sasl_mechanism"`
	SASLUsername           string `mapstructure:"sasl_username"`
	SASLPassword           string `mapstructure:"sasl_password"`
	SSLCALocation          string `mapstructure:"ssl_ca_location"`
	SSLCertificateLocation string `mapstructure:"ssl_certificate_location"`
	SSLKeyLocation         string `mapstructure:"ssl_key_location"`
}

type KafkaProducer struct {
	config   Config
	producer *kafka.Producer
}

func New(config Config) (*KafkaProducer, error) {
	configMap := &kafka.ConfigMap{
		"bootstrap.servers": config.BootstrapServers,
		"acks":              config.Acks,
		"retries":           config.Retries,
	}
	setIfNotEmpty(configMap, "security.protocol", config.SecurityProtocol)
	setIfNotEmpty(configMap, "sasl.mechanism", config.SASLMechanism)
	setIfNotEmpty(configMap, "sasl.username", config.SASLUsername)
	setIfNotEmpty(configMap, "sasl.password", config.SASLPassword)
	setIfNotEmpty(configMap, "ssl.ca.location", config.SSLCALocation)
	setIfNotEmpty(configMap, "ssl.certificate.location", config.SSLCertificateLocation)
	setIfNotEmpty(configMap, "ssl.key.location", config.SSLKeyLocation)

	p, err := kafka.NewProducer(configMap)
	if err != nil {
		return nil, fmt.Errorf("error creating kafka producer: %w", err)
	}
	return &KafkaProducer{
		config:   config,
		producer: p,
	}, nil
}

func setIfNotEmpty(configMap *kafka.ConfigMap, key, value string) {
	if value != "" {
		_ = configMap.SetKey(key, value)
	}
}
