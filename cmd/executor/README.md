# Crawler Executor service

## Overall description

This service is wrapper API service, which proxies incoming requests to Crawler following some additional rules.

### Current state
#### Functional requirements

- [x] Choosing between simple and headless Crawling backend via ML algorithm (also known as "smart" mode)
- [x] Can maintain "polite crawling" rules:
    - [x] only 1 request should be executed in parallel for domain
    - [x] waits for required amount of time between requests
- [x] Can handle multiple requests for single domain if needed

#### Non-functional requirements
- [x] Logging (but requires refactoring)
- [x] API request validation
- [x] Build and deploy
- [ ] Implement cache on Executor side
- [ ] API request authorization
- [ ] API request rate limiting
- [ ] Fault tolerance (there're some basic rules, but no strict guarantees)

### Abstractions
Here's some basic abstractions which customize crawling behavior:
- `EventProvider` - interface for event publishing, possible options:
    - [x] `KafkaEventProvider` - performs messaging through Kafka
    - [x] `BareEventProvider` - sends events to Golang channels directly without any external state
- `TaskExecutor` - interface for task execution, possible options:
    - [x] `RestyExecutor` - performs HTTP requests to Crawler service via Resty
    - [ ] `PubSubExecutor` (not implemented yet) - should add pending requests to Crawler service queue
    and wait for response
- `StateProvider` - interface for maintaining state, possible options:
    - [x] `RedisStateProvider` - using Redis as state storage ensures global per-domain lock
    - [x] `InMemoryStateProvider` (not implemented yet) - can only be used for maintaining per-domain lock
    across parallel requests within single instance
- `StorageProvider` - interface wgich request handler should use to store response, possible options:
    - [x] `RedisStorageProvider` - stores response through Redis
    - [x] `InMemoryStorageProvider` - stores response in-memory
- `PubSubProvider` - interface which request handler should use to subscribe for response, possible options:
    - [x] `RedisPubSubProvider` - subscribes for response through Redis PubSub
    - [x] `InMemoryPubSubProvider` (not implemented yet) - can only be used for maintaining per-domain lock
- `RequestHandler` - programming entity which realizes request processing logic, possible options:
    - [x] Single handler - handles single request (works pretty the same as Crawler service but with per-domain lock)
    - [x] WV handler - implements Web Verification crawling logic
    - [ ] CE handler - implements Contact Extraction crawling logic


### Interaction with Crawler Executor service

Crawler Executor service repeats API of Crawler service, so it can be used
in backward compatibility mode by sending HTTP requests.

Here's also additional `polite` query parameter for `/parse` endpoint which
will pause crawling until response for previous request is received. It's off
by defualt to ensure backward compatibility.

However, we can also extend current functionality to make Crawler Executor service
a part of event-based pipeline.

## Main concepts

### Request flow
```mermaid
sequenceDiagram
    title Single request flow
    participant Client
    participant Crawler Executor
    participant Crawler Executor 2
    participant Crawler
    participant State Provider
    participant PubSub Provider
    Client->>Crawler Executor: Sends HTTP request
    Crawler Executor->>State Provider: Registers request
    Crawler Executor ->> PubSub Provider: Subscribing for channel for current request ID
    Crawler Executor ->> State Provider: Trying to acquire lock for that domain
    alt is busy
        Note over Crawler Executor, State Provider: Waiting for this request for domain to finish
    else lock is free
    Crawler Executor 2 ->>State Provider: Retrieves request data
    State Provider ->> Crawler Executor 2: Returns request data
    Crawler Executor 2 -->>Crawler: Starts request
    Crawler Executor 2 -->> State Provider: Sends periodic heartbeats to ensure that lock should still be alive
    Crawler -->> Crawler Executor 2: Returns response
    Crawler Executor 2 -->> PubSub Provider: Pushing message with response body to pubsub channel for that request
    PubSub Provider -->> Crawler Executor: Sends message to subscriber
    Crawler Executor -->> Client: Returns response
    end
```
### Per-domain state

"Polite crawling" rules are handled by maintaiting per-domain state stored in State Provider.
```mermaid
---
title: Domain state
---
stateDiagram-v2
    [*] --> Free
    state Locked {
        [*] --> RequestSent
        RequestSent --> GotResponse
        GotResponse --> RequestSent: There's more requests to process
        GotResponse --> [*]: No more requests for domain

    }
    Free --> Locked: Incoming request is sent
    Locked --> Free: No more requests for domain
```
*Note: If we use Redis-like storage as State Provider for all instances, we get shared domain lock across all instances.*
### Messaging
```mermaid
sequenceDiagram
    participant EventProvider
    participant IncomingRequestProcessor
    participant CrawlerRequestProcessor
    participant ScraperResponseProcessor
    par
        EventProvider -->> IncomingRequestProcessor: IncomingRequestEvent
    Note over IncomingRequestProcessor: - Register request<br/>- Try to lock domain
    alt domain lock is free
        IncomingRequestProcessor -->> EventProvider: Fires CrawlerRequestEvent
    end
    and Request processing loop
        loop
        EventProvider -->> CrawlerRequestProcessor: Recieves CrawlerRequestEvent
        Note over CrawlerRequestProcessor: Sends request via TaskExecutor interface
        CrawlerRequestProcessor -->> EventProvider: Fires ScraperResponseEvent
        EventProvider -->> ScraperResponseProcessor: Recieves ScraperResponseEvent
        Note over ScraperResponseProcessor: Clean up request data<br/>Checks other pending requests for that domain
        alt there're pending requests for domain
        ScraperResponseProcessor -->>EventProvider: Fires CrawlerRequestEvent
        end
    end
    end
```

### Incoming request processing

`IncomingRequestEvent` contains:
- `request_id` — unique request ID
- `request` — crawling request data
- `execution_mode` — selects which crawling logic will be applied, possible ones: `single`, `wv`, `ce`
- `bypass_lock` — flag which indicates that this request will be rude

Incoming request processing involves following steps:
1. Storing request body in `StateProvider`
2. Retrieving domain from URL and trying to acquire lock for him
   - Firing `CrawlerRequestEvent` in case handler was able to acquire lock
   - Adding current url to waitlist for that domain otherwise
3. Launchs required handler (`simple`, `wv` or `ce`, ...) which subscribes to channel and waits for response

#### About request handlers

Request handlers in context of processing `IncomingRequestEvent` are simply functions which listen to `PubSubProvider` events and react on them probably firing new `CrawlerRequestEvent`s.

Such implentation allows to perform series of request of any complexity.

### Crawler request processing

`CrawlerRequestEvent` contains:
1. `request_id` — ID of Crawler request
2. `domain` — corresponding domain for that URL

Crawler request processing involves following steps:
1. Retrieving request body
2. Adding request to list of active ones
3. Running request on required `TaskExecutor`
4. Removing request from list of active ones
5. Saving response to `StateProvider`
6. Firing `ScraperResponse event`
7. Cleaning up request data if all previous steps are finished

### Crawler response processing

`ScraperResponseEvent` contains:
1. `request_id` — ID of Crawler request
2. `domain` — corresponding domain for that URL

Crawler response processor tries to select next request for that domain and fires new `CrawlerRequestEvent`.
