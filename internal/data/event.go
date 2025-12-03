package data

import (
	"context"
	"krtplate/internal/biz"

	"github.com/IBM/sarama"
	"github.com/go-kratos/kratos/v2/log"
)

type eventRepo struct {
	data *Data
	log  *log.Helper
}

// NewEventRepo .
func NewEventRepo(data *Data, logger log.Logger) biz.EventRepo {
	return &eventRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *eventRepo) Send(ctx context.Context, topic, msg string) error {
	msgObj := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(msg),
	}
	partition, offset, err := r.data.kafka.SendMessage(msgObj)
	if err != nil {
		return err
	}
	r.log.Infof("Sent message to partition %d at offset %d", partition, offset)
	return nil
}
