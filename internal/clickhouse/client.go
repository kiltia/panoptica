// Package clickhouse contains Clickhouse client implementation.
//
// In this project, it's primarily used to store URL and domain metadata.
package clickhouse

import (
	"context"
	"fmt"
	"time"

	"crawler/internal/scraper/config"
	"crawler/pkg/scraper"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"go.uber.org/zap"
)

type ClickhouseProvider struct {
	conn         driver.Conn
	queue        chan scraper.Metadata
	canCloseConn chan bool
	cfg          *config.MetadataConfig
}

func NewProvider(
	ctx context.Context,
	cfg *config.MetadataConfig,
) (
	client *ClickhouseProvider,
	err error,
) {
	zap.S().Info("Opening connection to the ClickHouse server")
	var conn driver.Conn
	conn, err = clickhouse.Open(&clickhouse.Options{
		Addr: []string{
			fmt.Sprintf(
				"%s:%s",
				cfg.Connection.Host,
				cfg.Connection.Port,
			),
		},
		Auth: clickhouse.Auth{
			Database: cfg.Connection.Database,
			Username: cfg.Connection.Username,
			Password: cfg.Connection.Password,
		},
	})
	if err != nil {
		return nil, fmt.Errorf(
			"opening connection to ClickHouse server: %w",
			err,
		)
	}

	zap.S().Info("Successfully connected to the ClickHouse server")
	client = &ClickhouseProvider{
		conn: conn,
		queue: make(
			chan scraper.Metadata,
			cfg.BatchSize,
		),
		canCloseConn: make(chan bool, 1),
		cfg:          cfg,
	}

	go client.QueueMonitor(ctx)
	return client, err
}

func (mc *ClickhouseProvider) Push(
	ctx context.Context,
	rec scraper.Metadata,
) {
	select {
	case <-ctx.Done():
		zap.S().Warn("Context is closed, deflecting Push operation")
		return
	default:
		zap.S().Debug("Pushing metadata into the queue")
		mc.queue <- rec
		zap.S().Debug("Pushed metadata into the queue")
	}
}

func (mc *ClickhouseProvider) QueueMonitor(ctx context.Context) {
	zap.S().Debug("Watching over the metadata queue")

	nextUnload := time.Now().Add(mc.cfg.UnloadTimeout)
	var buffer []scraper.Metadata
Loop:
	for {
		select {
		case <-ctx.Done():
			zap.S().Debug("Context is cancelled, unloading and exiting")
			if len(buffer) > 0 {
				mc.unloadBatch(context.Background(), buffer)
			}
			mc.canCloseConn <- true
			break Loop

		case rec := <-mc.queue:
			buffer = append(buffer, rec)
			if len(buffer) >= mc.cfg.BatchSize {
				mc.unloadBatch(ctx, buffer)
				buffer = nil
				nextUnload = time.Now().Add(mc.cfg.UnloadTimeout)
			}

		case <-time.After(time.Until(nextUnload)):
			if len(buffer) > 0 {
				zap.S().Debug(
					"Too much time has passed since last operation, unloading now",
				)
				mc.unloadBatch(ctx, buffer)
				buffer = nil
				nextUnload = time.Now().Add(mc.cfg.UnloadTimeout)
			}
		}
	}

	zap.S().Debug("Stopped watching over the metadata queue")
}

func (mc *ClickhouseProvider) Close() {
	<-mc.canCloseConn
	_ = mc.conn.Close()
	close(mc.queue)
	close(mc.canCloseConn)
}

func (mc *ClickhouseProvider) unloadBatch(
	ctx context.Context,
	batch []scraper.Metadata,
) {
	zap.S().Info("Unloading metadata batch to the database")

	batchLength := len(batch)
	for i := range batchLength {
		query := batch[i].InsertQuery()
		params := batch[i].QueryParams()

		zap.S().Debug(
			"Sending query to the database",
		)

		err := mc.conn.AsyncInsert(ctx, query, false, params...)
		// NOTE(evgenymng): err != nil doesn't guarantee, that there
		// aren't any errors during the insertion operation.
		if err != nil {
			zap.S().Warnw(
				"Got an error while writing metadata record to the database",
				"error", err,
			)
		}
	}

	zap.S().Info(
		"Saved metadata batch to the database",
	)
}
