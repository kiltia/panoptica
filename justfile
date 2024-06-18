parse-test:
    @http :8010/parse api_key=='aboba' url=='curtis.myshaklee.com' headless_browser==0 force_refresh==true

format:
    @gofumpt -l -w .
    @goimports -l -w .
    @golines -l -w -m 80 .

lint:
    @golangci-lint run

test:
    @go test ./internal/parser/test -v
