package clickhouse

import (
	"context"
	"fmt"
	"time"

	"crawler/internal/config"
	"crawler/internal/log"
	"crawler/internal/metadata"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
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
	logObject := log.L{
		Event: log.LogEventClickHouseConnect,
	}

	log.S.Infow("Opening connection to the ClickHouse server", logObject)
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
		logObject.Error = err
		log.S.Errorw(
			"Failed to open a connection to the ClickHouse server",
			logObject,
		)
		return nil, err
	}

	log.S.Infow("Successfully connected to the ClickHouse server", logObject)
	client = &ClickHouseClient{
		conn: conn,
		queue: make(
			chan metadata.Metadata,
			config.AppConfig.Metadata.BatchSize,
		),
		canCloseConn: make(chan bool, 1),
	}
	return client, err
}

func (client *ClickHouseClient) Push(
	ctx context.Context,
	rec metadata.Metadata,
) {
	logObject := log.L{
		Event: log.LogEventMetadataPush,
	}

	select {
	case <-ctx.Done():
		log.S.Warnw("Context is closed, deflecting Push operation", logObject)
		return
	default:
		log.S.Debugw("Pushing metadata into the queue", logObject)
		client.queue <- rec
		log.S.Debugw("Pushed metadata into the queue", logObject)
	}
}

func (client *ClickHouseClient) QueueMonitor(ctx context.Context) {
	logObject := log.L{Event: log.LogEventMetadataQueueMonitor}
	log.S.Debugw("Watching over the metadata queue", logObject)

	nextUnload := time.Now().Add(
		time.Duration(config.AppConfig.Metadata.UnloadTimeout) * time.Second,
	)
	var buffer []metadata.Metadata
Loop:
	for {
		select {
		case <-ctx.Done():
			log.S.Debugw("Context is cancelled, unloading and exiting", logObject)
			if len(buffer) > 0 {
				client.unloadBatch(context.Background(), buffer)
			}
			client.canCloseConn <- true
			break Loop

		case rec := <-client.queue:
			buffer = append(buffer, rec)
			if len(buffer) >= config.AppConfig.Metadata.BatchSize {
				client.unloadBatch(ctx, buffer)
				buffer = nil
				nextUnload = time.Now().Add(
					time.Duration(config.AppConfig.Metadata.UnloadTimeout) * time.Second,
				)
			}

		case <-time.After(time.Until(nextUnload)):
			if len(buffer) > 0 {
				log.S.Debugw(
					"Too much time has passed since last operation, unloading now",
					logObject,
				)
				client.unloadBatch(ctx, buffer)
				buffer = nil
				nextUnload = time.Now().Add(
					time.Duration(config.AppConfig.Metadata.UnloadTimeout) * time.Second,
				)
			}
		}
	}

	log.S.Debugw("Stopped watching over the metadata queue", logObject)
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
	logObject := log.L{
		Event: log.LogEventMetadataUnload,
	}
	log.S.Debugw("Unloading metadata batch to the database", logObject)

	batchLength := len(batch)
	var errors []error
	for i := 0; i < batchLength; i++ {
		query := batch[i].InsertQuery()
		params := batch[i].QueryParams()

		lo := logObject
		lo.Extra = []any{"query", query, "params", params}
		log.S.Debugw("Sending query to the database", lo)

		err := client.conn.AsyncInsert(ctx, query, false, params...)
		// NOTE(evgenymng): err != nil doesn't guarantee, that there
		// aren't any errors during the insertion operation.
		if err != nil {
			logObject.Error = err
			log.S.Warnw(
				"Got an error while writing metadata record to the database",
				logObject,
			)
			errors = append(errors, err)
		}
	}

	numErrors := len(errors)
	if numErrors > 1 {
		logObject.Error = fmt.Errorf(
			"%v (+ %d more)",
			errors[0],
			len(errors)-1,
		)
	} else if numErrors > 0 {
		logObject.Error = errors[0]
	}

	logObject.Extra = []any{
		"total", batchLength,
		"successful", batchLength - numErrors,
	}
	log.S.Debugw("Saved metadata batch to the database", logObject)
}
