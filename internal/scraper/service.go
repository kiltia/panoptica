package scraper

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"crawler/internal/mongodb"
	"crawler/internal/noop"
	"crawler/internal/scraper/config"
	"crawler/internal/scraper/parser"
	"crawler/internal/scraper/parser/contparser/htmlparser"
	"crawler/pkg/dnscache"
	"crawler/pkg/errors"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"
	"crawler/pkg/urls/urlparse"

	"github.com/redis/go-redis/v9"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

func initMongoClient(
	ctx context.Context,
	cfg *config.MongoConfig,
) (*mongo.Client, error) {
	client, err := mongo.Connect(
		ctx,
		options.Client().SetAuth(options.Credential{
			Username: cfg.Username,
			Password: cfg.Password,
		}).SetHosts(
			[]string{
				fmt.Sprintf(
					"%s:%s",
					cfg.Host,
					cfg.Port,
				),
			},
		),
	)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	err = client.Ping(pingCtx, readpref.Primary())
	if err != nil {
		return nil, err
	}

	return client, nil
}

type ScraperService struct {
	SimpleFetcher   PageFetcher
	HeadlessFetcher PageFetcher
	Parser          *parser.Parser
}

func NewScraperService(
	ctx context.Context,
	cfg *config.Config,
) (*ScraperService, error) {
	otelzap.L().Ctx(ctx).Debug("Initializing scraper service")

	var mongoClient *mongo.Client
	var simpleCache PageCache
	var robotsCache RobotsCache
	var headlessCache PageCache
	if cfg.EnableCache {
		zap.S().Info("Initializing MongoDB client")
		var err error
		mongoClient, err = initMongoClient(ctx, &cfg.Mongo)
		if err != nil {
			return nil, fmt.Errorf("initializing mongodb: %w", err)
		}
		zap.S().Info("MongoDB client initialized")
		simpleCache, err = mongodb.NewRepository(
			ctx,
			mongoClient,
			mongodb.CollectionFastRotateSimple,
			&cfg.Mongo,
		)
		if err != nil {
			return nil, fmt.Errorf("creating simple cache: %w", err)
		}
		headlessCache, err = mongodb.NewRepository(
			ctx,
			mongoClient,
			mongodb.CollectionFastRotateHeadless,
			&cfg.Mongo,
		)
		if err != nil {
			return nil, fmt.Errorf("creating headless cache: %w", err)
		}
		robotsCache, err = mongodb.NewRepository(
			ctx,
			mongoClient,
			mongodb.CollectionRobots,
			&cfg.Mongo,
		)
		if err != nil {
			return nil, fmt.Errorf("creating robots cache: %w", err)
		}
	} else {
		simpleCache = noop.NewNoopPageCache()
		headlessCache = noop.NewNoopPageCache()
		robotsCache = noop.NewNoopRobotsCache()
	}
	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.Redis.GetAddr(),
	})
	var dnsCache dnscache.DNSCache
	zap.S().Infow("Initializing DNS cache", "type", cfg.DNSCache)
	switch cfg.DNSCache {
	case dnscache.DNSCacheNameInMemory:
		inmemory := dnscache.NewInMemoryCache()
		inmemory.Logger = zap.S()
		dnsCache = inmemory
	case dnscache.DNSCacheNameRedis:
		redisCache := dnscache.NewRedisCache(redisClient)
		redisCache.Logger = zap.S()
		dnsCache = redisCache
	case dnscache.DNSCacheNameNoop:
		dnsCache = &dnscache.NoopCache{}
	}

	simpleFetcher, err := NewSimpleFetcher(
		ctx,
		&cfg.Simple,
		simpleCache,
		robotsCache,
		dnsCache,
	)
	if err != nil {
		return nil, fmt.Errorf("initializing simple fetcher: %w", err)
	}

	var headlessFetcher PageFetcher
	if cfg.EnableHeadless {
		headlessFetcher, err = NewHeadlessFetcher(
			ctx,
			&cfg.Headless,
			headlessCache,
		)
		if err != nil {
			return nil, fmt.Errorf("initializing headless fetcher: %w", err)
		}
	}

	parser := parser.New()

	return &ScraperService{
		SimpleFetcher:   simpleFetcher,
		HeadlessFetcher: headlessFetcher,
		Parser:          parser,
	}, nil
}

// ScrapePage completes isngle [scraper.ScrapeRequest]
func (s *ScraperService) ScrapePage(
	ctx context.Context,
	in *scraper.ScrapeRequest,
) (*scraper.ScrapeResponse, error) {
	tracer := otel.Tracer("scraper")
	ctx, span := tracer.Start(ctx, "ScrapePage",
		trace.WithAttributes(
			attribute.String("url", in.URL),
			attribute.String("headless_strategy", fmt.Sprint(in.HeadlessMode)),
		),
	)
	defer span.End()
	defer func() {
		if in.DebugSleep != 0 {
			time.Sleep(time.Duration(in.DebugSleep) * time.Second)
		}
	}()

	out := &scraper.ScrapeResponse{}
	out.AddRequestData(in)

	fetchOptions := scraper.FetchOptions{
		URL:             in.URL,
		Strat:           in.HeadlessMode,
		ForceRefresh:    in.ForceRefresh,
		SkipRobotsCheck: in.SkipRobotsCheck,
	}

	data, triedOptions, err := func(ctx context.Context) (data scraper.FetchResult, triedOptions []string, err error) {
		ctx, span := tracer.Start(
			ctx,
			"FetchData",
			trace.WithAttributes(attribute.String("url", fetchOptions.URL)),
		)
		defer span.End()
		parsedURL, err := urlparse.Parse(fetchOptions.URL)
		if err != nil {
			return data, triedOptions, err
		}
		urlOptions, err := urls.GetURLOptions(parsedURL)
		if err != nil {
			return data, triedOptions, err
		}

		var fetcher PageFetcher
		switch fetchOptions.Strat {
		case scraper.ModeHeadless:
			fetcher = s.HeadlessFetcher
		case scraper.ModeSimple:
			fetcher = s.SimpleFetcher
		default:
			otelzap.S().Ctx(ctx).
				Warnf("Unknown headless strategy, fallback to simple strategy: %s", fetchOptions.Strat)
			fetcher = s.SimpleFetcher
		}
		otelzap.S().Ctx(ctx).Debugw("URL variants", "variants", urlOptions)
		for _, tryURL := range urlOptions {
			triedOptions = append(triedOptions, tryURL.String())
			data, err = fetcher.Do(ctx, &tryURL, fetchOptions)
			if err == nil {
				break
			}
		}
		return data, triedOptions, err
	}(
		ctx,
	)

	out.AddFetchedData(triedOptions, &data)
	if err != nil && !data.CanBeParsed() {
		otelzap.S().Ctx(ctx).Debugw("Website data parsing failed", "error", err)
		converted, ok := err.(*errors.CrawlerError)
		span.RecordError(err)
		if ok {
			out.Error = converted
			return out, nil
		}
		return out, err
	}

	parsed, err := func() (parsed scraper.ParserResult, err error) {
		ctx, span := tracer.Start(
			ctx,
			"ParseData",
			trace.WithAttributes(attribute.String("url", data.FinalURL)),
		)
		defer span.End()
		parsed, err = s.Parser.Parse(
			ctx,
			io.NopCloser(strings.NewReader(*data.Content)),
			data.Certificate,
			data.FinalURL,
			htmlparser.ParserFlags{
				ParseMarkdown: in.ParseMarkdown,
				ParseEmails:   in.ParseEmails,
			},
		)
		if err != nil {
			span.RecordError(err)
		}
		return parsed, err
	}()
	if err != nil {
		span.RecordError(err)
		return out, err
	}
	otelzap.Ctx(ctx).Debug("Website data parsing successful")

	out.AddParsedData(&parsed)

	return out, nil
}
