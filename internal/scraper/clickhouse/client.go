package clickhouse

import (
	"context"
	"fmt"
	"time"

	"crawler/internal/scraper/config"
	"crawler/internal/scraper/metadata"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"go.uber.org/zap"
)

type ClickHouseClient struct {
	conn         driver.Conn
	queue        chan metadata.Metadata
	canCloseConn chan bool
}

func New(
	host string,
	port string,
	database string,
	username string,
	password string,
) (
	client *ClickHouseClient,
	err error,
) {
	zap.S().Info("Opening connection to the ClickHouse server")
	var conn driver.Conn
	conn, err = clickhouse.Open(&clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%s", host, port)},
		Auth: clickhouse.Auth{
			Database: database,
			Username: username,
			Password: password,
		},
	})
	if err != nil {
		zap.S().Errorw(
			"Failed to open a connection to the ClickHouse server",
			"error", err,
		)
		return nil, err
	}

	zap.S().Info("Successfully connected to the ClickHouse server")
	client = &ClickHouseClient{
		conn: conn,
		queue: make(
			chan metadata.Metadata,
			config.C.Metadata.BatchSize,
		),
		canCloseConn: make(chan bool, 1),
	}
	return client, err
}

func (client *ClickHouseClient) Push(
	ctx context.Context,
	rec metadata.Metadata,
) {
	select {
	case <-ctx.Done():
		zap.S().Warn("Context is closed, deflecting Push operation")
		return
	default:
		zap.S().Debug("Pushing metadata into the queue")
		client.queue <- rec
		zap.S().Debug("Pushed metadata into the queue")
	}
}

func (client *ClickHouseClient) QueueMonitor(ctx context.Context) {
	zap.S().Debug("Watching over the metadata queue")

	nextUnload := time.Now().Add(config.C.Metadata.UnloadTimeout)
	var buffer []metadata.Metadata
Loop:
	for {
		select {
		case <-ctx.Done():
			zap.S().Debug("Context is cancelled, unloading and exiting")
			if len(buffer) > 0 {
				client.unloadBatch(context.Background(), buffer)
			}
			client.canCloseConn <- true
			break Loop

		case rec := <-client.queue:
			buffer = append(buffer, rec)
			if len(buffer) >= config.C.Metadata.BatchSize {
				client.unloadBatch(ctx, buffer)
				buffer = nil
				nextUnload = time.Now().Add(config.C.Metadata.UnloadTimeout)
			}

		case <-time.After(time.Until(nextUnload)):
			if len(buffer) > 0 {
				zap.S().Debug(
					"Too much time has passed since last operation, unloading now",
				)
				client.unloadBatch(ctx, buffer)
				buffer = nil
				nextUnload = time.Now().Add(config.C.Metadata.UnloadTimeout)
			}
		}
	}

	zap.S().Debug("Stopped watching over the metadata queue")
}

func (client *ClickHouseClient) Close() {
	<-client.canCloseConn
	_ = client.conn.Close()
	close(client.queue)
	close(client.canCloseConn)
}

func (client *ClickHouseClient) unloadBatch(
	ctx context.Context,
	batch []metadata.Metadata,
) {
	zap.S().Debug("Unloading metadata batch to the database")

	batchLength := len(batch)
	for i := range batchLength {
		query := batch[i].InsertQuery()
		params := batch[i].QueryParams()

		zap.S().Debug(
			"Sending query to the database",
		)

		err := client.conn.AsyncInsert(ctx, query, false, params...)
		// NOTE(evgenymng): err != nil doesn't guarantee, that there
		// aren't any errors during the insertion operation.
		if err != nil {
			zap.S().Warnw(
				"Got an error while writing metadata record to the database",
				"error", err,
			)
		}
	}

	zap.S().Debug(
		"Saved metadata batch to the database",
	)
}
