package data

import (
	"krtplate/internal/conf"

	"github.com/IBM/sarama"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewUserRepo, NewEventRepo)

// Data .
type Data struct {
	db    *gorm.DB
	rdb   *redis.Client
	kafka sarama.SyncProducer
}

// NewData .
func NewData(c *conf.Data, logger log.Logger) (*Data, func(), error) {
	log := log.NewHelper(logger)

	// MySQL
	db, err := gorm.Open(mysql.Open(c.Database.Source), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}

	// Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:         c.Redis.Addr,
		Password:     c.Redis.Password,
		ReadTimeout:  c.Redis.ReadTimeout.AsDuration(),
		WriteTimeout: c.Redis.WriteTimeout.AsDuration(),
	})

	// Kafka
	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5
	config.Producer.Return.Successes = true
	kafka, err := sarama.NewSyncProducer(c.Kafka.Addrs, config)
	if err != nil {
		return nil, nil, err
	}

	d := &Data{
		db:    db,
		rdb:   rdb,
		kafka: kafka,
	}

	cleanup := func() {
		log.Info("closing the data resources")
		if err := d.rdb.Close(); err != nil {
			log.Error(err)
		}
		if err := d.kafka.Close(); err != nil {
			log.Error(err)
		}
	}
	return d, cleanup, nil
}
