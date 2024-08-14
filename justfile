parse-test:
    @http http-api.crawler.host/parse \
        api_key=='4f2d3ae6-8285-4e1b-be15-1204ed692e13' \
        url=='https://gmpg.org/xfn/' \
        headless_browser==false \
        force_refresh==true

table-test:
    @http http-api.crawler.host/table \
        api_key=='4f2d3ae6-8285-4e1b-be15-1204ed692e13' \
        url=='https://pl.wikipedia.org/wiki/Energetyka_wiatrowa_w_Polsce' \
        headless_browser==false \
        force_refresh==true

delay-test:
    @http http-api.crawler.host/delay \
        api_key=='4f2d3ae6-8285-4e1b-be15-1204ed692e13' \
        seconds==5

format:
    @goimports -l -w cmd internal
    @gofumpt -l -w cmd internal
    @golines -w -m 80 cmd internal

check-format:
    @goimports -d cmd internal
    @gofumpt -d cmd internal
    @golines --dry-run -m 80 cmd internal

lint:
    @golangci-lint run ./cmd/... ./internal/...

gen-docs:
    @swag init \
        -d ./cmd/crawler,./internal \
        --collectionFormat multi \
        --parseInternal \
        -o ./docs/v1 \
        --outputTypes go \
        --packageName v1docs

format-docs:
    @swag fmt \
        -d ./cmd/crawler,./internal/server/routes/v1

test:
    @go test ./cmd/... ./internal/... -v

pre-commit: format format-docs gen-docs lint test
