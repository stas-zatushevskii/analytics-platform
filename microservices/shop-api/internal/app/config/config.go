package config

import (
	kafka_producers "shop/internal/app/adapters/kafka-adapter"
	"shop/internal/app/generator"
	schema_registry "shop/internal/pkg/shema-registry"
)

type Config struct {
	KafkaProducer  kafka_producers.Config
	SchemaRegistry schema_registry.Config
	Generator      generator.Config
}
