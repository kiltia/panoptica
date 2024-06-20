parse-test:
    @http :8010/parse api_key=='4f2d3ae6-8285-4e1b-be15-1204ed692e13' url=='corp.herculex.ai' headless_browser==0 force_refresh==true

format:
    @gofumpt -l -w cmd internal
    @goimports -l -w cmd internal
    @golines -l -w -m 80 cmd internal

lint:
    @golangci-lint run

test:
    @go test ./internal/parser/test -v
