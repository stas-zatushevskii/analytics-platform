package schema_registry

import (
	"errors"
	"fmt"

	"github.com/confluentinc/confluent-kafka-go/v2/schemaregistry"
	"github.com/confluentinc/confluent-kafka-go/v2/schemaregistry/serde"
	"github.com/confluentinc/confluent-kafka-go/v2/schemaregistry/serde/jsonschema"
)

var (
	ErrSerializationFailed = errors.New("failed to serialize schema")
)

type Config struct {
	SchemaRegistryURL string `mapstructure:"schema_registry_url"`
}

func NewSerializer(config Config) (*jsonschema.Serializer, error) {
	srClient, err := schemaregistry.NewClient(schemaregistry.NewConfig(config.SchemaRegistryURL))
	if err != nil {
		return nil, fmt.Errorf("error creating schema registry client: %w", err)
	}

	serializer, err := jsonschema.NewSerializer(srClient, serde.ValueSerde, jsonschema.NewSerializerConfig())
	if err != nil {
		return nil, fmt.Errorf("failed to create json schema serializer: %v", err)
	}

	return serializer, nil
}

func NewDeserializer(config Config) (*jsonschema.Deserializer, error) {
	srClient, err := schemaregistry.NewClient(schemaregistry.NewConfig(config.SchemaRegistryURL))
	if err != nil {
		return nil, fmt.Errorf("error creating schema registry client: %w", err)
	}

	deserializer, err := jsonschema.NewDeserializer(srClient, serde.ValueSerde, jsonschema.NewDeserializerConfig())
	if err != nil {
		return nil, fmt.Errorf("failed to create json schema deserializer: %v", err)
	}

	return deserializer, nil
}
