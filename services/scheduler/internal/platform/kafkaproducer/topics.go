package kafkaproducer

import (
	"context"
	"fmt"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/kafkaproducer/utils"
)

type TopicSpec struct {
	Name       string
	Partitions int
	Config     map[string]string
}

func topicSpecs(postsPartitions int, interactedPartitions int) []TopicSpec {
	if postsPartitions <= 0 {
		postsPartitions = defaultPostsPartitions
	}
	if interactedPartitions <= 0 {
		interactedPartitions = defaultInteractedPartitions
	}
	return []TopicSpec{
		{
			Name:       topicPosts,
			Partitions: postsPartitions,
			Config:     map[string]string{"max.message.bytes": postsMaxMessageBytes},
		},
		{
			Name:       topicUserInteracted,
			Partitions: interactedPartitions,
			Config:     map[string]string{"retention.ms": userInteractedRetentionMs},
		},
	}
}

func topicConfigs(topics []TopicSpec) []kafka.TopicConfig {
	configs := make([]kafka.TopicConfig, 0, len(topics))
	for _, topic := range topics {
		entries := make([]kafka.ConfigEntry, 0, len(topic.Config))
		for name, value := range topic.Config {
			entries = append(entries, kafka.ConfigEntry{ConfigName: name, ConfigValue: value})
		}
		configs = append(configs, kafka.TopicConfig{
			Topic:             topic.Name,
			NumPartitions:     topic.Partitions,
			ReplicationFactor: -1,
			ConfigEntries:     entries,
		})
	}
	return configs
}

type kafkaAdmin struct {
	brokers      []string
	logger       *zap.Logger
	createTopics TopicCreator
	metadata     TopicMetadata
	transport    *kafka.Transport
}

func (a *kafkaAdmin) Ensure(ctx context.Context, topics []TopicSpec) error {
	client := kafka.Client{Addr: kafka.TCP(a.brokers...), Timeout: ensureTimeout}
	if a.transport != nil {
		client.Transport = a.transport
	}

	createTopics := a.createTopics
	if createTopics == nil {
		createTopics = func(ctx context.Context, configs []kafka.TopicConfig) (*kafka.CreateTopicsResponse, error) {
			return client.CreateTopics(ctx, &kafka.CreateTopicsRequest{Addr: client.Addr, Topics: configs})
		}
	}
	response, err := createTopics(ctx, topicConfigs(topics))
	if err != nil {
		return fmt.Errorf("kafka: create topics: %w", err)
	}

	if err := utils.TopicCreationErrors(response.Errors); err != nil {
		return err
	}

	a.verifyPartitions(ctx, &client, topics)
	return nil
}

func (a *kafkaAdmin) verifyPartitions(ctx context.Context, client *kafka.Client, topics []TopicSpec) {
	names := make([]string, 0, len(topics))
	for _, topic := range topics {
		names = append(names, topic.Name)
	}

	metadata := a.metadata
	if metadata == nil {
		metadata = func(ctx context.Context, names []string) (*kafka.MetadataResponse, error) {
			return client.Metadata(ctx, &kafka.MetadataRequest{Addr: client.Addr, Topics: names})
		}
	}
	response, err := metadata(ctx, names)
	if err != nil {
		if a.logger != nil {
			a.logger.Warn("kafka: topic partition check failed", zap.Error(err))
		}
		return
	}

	actual := utils.PartitionCounts(response.Topics)
	for _, topic := range topics {
		if count, ok := actual[topic.Name]; ok && count != topic.Partitions && a.logger != nil {
			a.logger.Warn("kafka: topic partition count differs from config",
				zap.String("topic", topic.Name),
				zap.Int("actual", count),
				zap.Int("desired", topic.Partitions))
		}
	}
}
