# Executor Service

## Overall description

This service is a wrapper API, which proxies incoming requests to the Web Scraper, following additional rules (such as polite scraping, per-domain locking, queue management, etc.).

### Current state
#### Functional requirements

- [x] Choosing between simple and headless scraping backend via ML algorithm ("smart" mode)
- [x] Maintains "polite scraping" rules:
    - [x] Only 1 request is executed in parallel per domain
    - [x] Waits for the required amount of time between requests
- [x] Can handle multiple requests for a single domain if needed

#### Non-functional requirements
- [x] Logging
- [x] API request validation
- [x] Build and deploy
- [ ] Streaming via Kafka/RabbitMQ
- [ ] API request authorization
- [ ] API request rate limiting
- [ ] Fault tolerance (basic rules, but no strict guarantees)

### Abstractions
These abstractions customize scraping behavior:
- `EventProvider` — interface for event publishing:
    - [x] `KafkaEventProvider` — messaging through Kafka
    - [x] `BareEventProvider` — in-memory events (no external state)
- `TaskExecutor` — interface for task execution:
    - [x] `RestyExecutor` — HTTP requests to Web Scraper
    - [ ] `PubSubExecutor`
- `StateProvider` — interface for state management:
    - [x] `RedisStateProvider` — global per-domain lock
    - [ ] `InMemoryStateProvider`
- `StorageProvider` — interface for storing responses:
    - [x] `RedisStorageProvider` — via Redis
    - [x] `InMemoryStorageProvider` — implements in-memory storage
- `PubSubProvider` — interface for subscribing to responses:
    - [x] `RedisPubSubProvider` — via Redis PubSub
    - [x] `InMemoryPubSubProvider` - implements in-memory pubsub logic via Golang channels
- `RequestHandler` — request processing logic:
    - [x] Single handler — handles single request
    - [x] WV handler — Web Verification logic
    - [ ] CE handler — Contact Extraction logic

### Interaction with Executor service

Executor service repeats the API of the Web Scraper, so it can be used in backward compatibility mode by sending HTTP requests. It also supports queue-based interaction.

There is an additional `polite` query parameter for the `/parse` endpoint, which will add "polite" rules. It's off by default to ensure backward compatibility.

Executor can also be a part of an event-based pipeline.

## Main concepts

### Request flow
```mermaid
sequenceDiagram
    title Single request flow
    participant Client
    participant Executor
    participant Executor 2
    participant Web Scraper
    participant State Provider
    participant PubSub Provider
    Client->>Executor: Sends HTTP/queue request
    Executor->>State Provider: Registers request
    Executor ->> PubSub Provider: Subscribes for channel for current request ID
    Executor ->> State Provider: Tries to acquire lock for that domain
    alt is busy
        Note over Executor, State Provider: Waiting for this request for domain to finish
    else lock is free
    Executor 2 ->>State Provider: Retrieves request data
    State Provider ->> Executor 2: Returns request data
    Executor 2 -->>Web Scraper: Starts request
    Executor 2 -->> State Provider: Sends periodic heartbeats to ensure that lock should still be alive
    Web Scraper -->> Executor 2: Returns response
    Executor 2 -->> PubSub Provider: Pushes message with response body to pubsub channel for that request
    PubSub Provider -->> Executor: Sends message to subscriber
    Executor -->> Client: Returns response
    end
```
### Per-domain state

"Polite scraping" rules are handled by maintaining per-domain state stored in State Provider.
```mermaid
---
title: Domain state
---
stateDiagram-v2
    [*] --> Free
    state Locked {
        [*] --> RequestSent
        RequestSent --> GotResponse
        GotResponse --> RequestSent: More requests to process
        GotResponse --> [*]: No more requests for domain
    }
    Free --> Locked: Incoming request is sent
    Locked --> Free: No more requests for domain
```
*Note: If Redis-like storage is used as State Provider for all instances, you get a shared domain lock across all instances.*

### Messaging
```mermaid
sequenceDiagram
    participant EventProvider
    participant IncomingRequestProcessor
    participant ScraperRequestProcessor
    participant ScraperResponseProcessor
    par
        EventProvider -->> IncomingRequestProcessor: IncomingRequestEvent
    Note over IncomingRequestProcessor: - Register request<br/>- Try to lock domain
    alt domain lock is free
        IncomingRequestProcessor -->> EventProvider: Fires ScraperRequestEvent
    end
    and Request processing loop
        loop
        EventProvider -->> ScraperRequestProcessor: Receives ScraperRequestEvent
        Note over ScraperRequestProcessor: Sends request via TaskExecutor interface
        ScraperRequestProcessor -->> EventProvider: Fires ScraperResponseEvent
        EventProvider -->> ScraperResponseProcessor: Receives ScraperResponseEvent
        Note over ScraperResponseProcessor: Clean up request data<br/>Checks other pending requests for that domain
        alt there are pending requests for domain
        ScraperResponseProcessor -->>EventProvider: Fires ScraperRequestEvent
        end
    end
    end
```

### Incoming request processing

`IncomingRequestEvent` contains:
- `request_id` — unique request ID
- `request` — scraping request data
- `execution_mode` — selects which scraping logic will be applied, possible ones: `single`, `wv`
- `bypass_lock` — flag which indicates that this request will be rude

Incoming request processing involves the following steps:
1. Storing request body in `StateProvider`
2. Retrieving domain from URL and trying to acquire lock for it
   - Firing `ScraperRequestEvent` if handler was able to acquire lock
   - Adding current url to waitlist for that domain otherwise
3. Launches required handler (`single`, `wv`, ...) which subscribes to channel and waits for response

#### About request handlers

Request handlers in the context of processing `IncomingRequestEvent` are functions which listen to `PubSubProvider` events and react on them, possibly firing new `IncomingRequestEvent`s.

Such implementation allows to perform series of requests of any complexity.

### Scraper request processing

`ScraperRequestEvent` contains:
1. `request_id` — ID of Scraper request
2. `domain` — corresponding domain for that URL

Scraper request processing involves the following steps:
1. Retrieving request body
2. Adding request to list of active ones
3. Running request on required `TaskExecutor`
4. Removing request from list of active ones
5. Saving response to `StateProvider`
6. Firing `ScraperResponseEvent`
7. Cleaning up request data if all previous steps are finished

### Scraper response processing

`ScraperResponseEvent` contains:
1. `request_id` — ID of Scraper request
2. `domain` — corresponding domain for that URL

Scraper response processor tries to select next request for that domain and fires new `ScraperRequestEvent`.

---

## Configuration

Default configuration settings for Executor are defined in `internal/executor/config/config.go`.

A detailed description of all configuration options and environment variables can be found in the main [README.md](../../README.md#configuration).
