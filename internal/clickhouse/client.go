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
	l := log.L().Tag(log.TagClickHouseConnect)
	log.S.Info("Opening connection to the ClickHouse server", l)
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
		log.S.Error(
			"Failed to open a connection to the ClickHouse server",
			l.Error(err),
		)
		return nil, err
	}

	log.S.Info("Successfully connected to the ClickHouse server", l)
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
	l := log.L().Tag(log.TagMetadataPush)
	select {
	case <-ctx.Done():
		log.S.Warn("Context is closed, deflecting Push operation", l)
		return
	default:
		log.S.Debug("Pushing metadata into the queue", l)
		client.queue <- rec
		log.S.Debug("Pushed metadata into the queue", l)
	}
}

func (client *ClickHouseClient) QueueMonitor(ctx context.Context) {
	l := log.L().Tag(log.TagMetadataQueueMonitor)
	log.S.Debug("Watching over the metadata queue", l)

	nextUnload := time.Now().Add(
		time.Duration(config.C.Metadata.UnloadTimeout) * time.Second,
	)
	var buffer []metadata.Metadata
Loop:
	for {
		select {
		case <-ctx.Done():
			log.S.Debug("Context is cancelled, unloading and exiting", l)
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
				nextUnload = time.Now().Add(
					time.Duration(config.C.Metadata.UnloadTimeout) * time.Second,
				)
			}

		case <-time.After(time.Until(nextUnload)):
			if len(buffer) > 0 {
				log.S.Debug(
					"Too much time has passed since last operation, unloading now",
					l,
				)
				client.unloadBatch(ctx, buffer)
				buffer = nil
				nextUnload = time.Now().Add(
					time.Duration(config.C.Metadata.UnloadTimeout) * time.Second,
				)
			}
		}
	}

	log.S.Debug("Stopped watching over the metadata queue", l)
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
	l := log.L().Tag(log.TagMetadataPush)
	log.S.Debug("Unloading metadata batch to the database", l)

	batchLength := len(batch)
	var errors []error
	for i := 0; i < batchLength; i++ {
		query := batch[i].InsertQuery()
		params := batch[i].QueryParams()

		log.S.Debug(
			"Sending query to the database",
			l.Add("query", query).Add("params", params),
		)

		err := client.conn.AsyncInsert(ctx, query, false, params...)
		// NOTE(evgenymng): err != nil doesn't guarantee, that there
		// aren't any errors during the insertion operation.
		if err != nil {
			log.S.Warn(
				"Got an error while writing metadata record to the database",
				l.Error(err),
			)
			errors = append(errors, err)
		}
	}

	numErrors := len(errors)
	if numErrors > 1 {
		l = l.Error(fmt.Errorf(
			"%v (+ %d more)",
			errors[0],
			len(errors)-1,
		))
	} else if numErrors > 0 {
		l = l.Error(errors[0])
	}

	log.S.Debug(
		"Saved metadata batch to the database",
		l.Add("total", batchLength).Add("successful", batchLength-numErrors),
	)
}
