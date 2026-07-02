package config

import (
	"errors"
	"strings"

	"github.com/spf13/viper"
)

func LoadConfig(path string) (config Config, err error) {
	viper.SetDefault("kafka_producer.bootstrap_servers", "localhost:19092")
	viper.SetDefault("kafka_producer.topic", "shop.products.raw")
	viper.SetDefault("kafka_producer.retries", 5)
	viper.SetDefault("kafka_producer.acks", "all")
	viper.SetDefault("schema_registry.schema_registry_url", "http://localhost:8081")
	viper.SetDefault("generator.data_source", "shop-data/products.json")
	viper.SetDefault("generator.generation_speed", "1s")

	viper.AddConfigPath(path)
	viper.SetConfigName("app")
	viper.SetConfigType("env")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()
	bindEnvs()

	err = viper.ReadInConfig()
	if err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return
		}
	}

	err = viper.Unmarshal(&config)
	return
}

func bindEnvs() {
	_ = viper.BindEnv("kafka_producer.bootstrap_servers", "KAFKA_BOOTSTRAP_SERVERS")
	_ = viper.BindEnv("kafka_producer.topic", "KAFKA_PRODUCTS_RAW_TOPIC")
	_ = viper.BindEnv("kafka_producer.retries", "KAFKA_PRODUCER_RETRIES")
	_ = viper.BindEnv("kafka_producer.acks", "KAFKA_PRODUCER_ACKS")
	_ = viper.BindEnv("kafka_producer.security_protocol", "KAFKA_SECURITY_PROTOCOL")
	_ = viper.BindEnv("kafka_producer.sasl_mechanism", "KAFKA_SASL_MECHANISM")
	_ = viper.BindEnv("kafka_producer.sasl_username", "KAFKA_SASL_USERNAME")
	_ = viper.BindEnv("kafka_producer.sasl_password", "KAFKA_SASL_PASSWORD")
	_ = viper.BindEnv("kafka_producer.ssl_ca_location", "KAFKA_SSL_CA_LOCATION")
	_ = viper.BindEnv("kafka_producer.ssl_certificate_location", "KAFKA_SSL_CERTIFICATE_LOCATION")
	_ = viper.BindEnv("kafka_producer.ssl_key_location", "KAFKA_SSL_KEY_LOCATION")
	_ = viper.BindEnv("schema_registry.schema_registry_url", "SCHEMA_REGISTRY_URL")
	_ = viper.BindEnv("generator.data_source", "SHOP_DATA_SOURCE")
	_ = viper.BindEnv("generator.generation_speed", "SHOP_GENERATION_SPEED")
}
