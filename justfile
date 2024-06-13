parse-test:
    @http :8081/parse api_key=='c7uQfLqkT0eRzLFEFp3E' url=='https://apple.com' headless_browser=='false'

format:
    @gofumpt -l -w .
    @goimports -l -w .
    @golines -l -w -m 80 .

lint:
    @golangci-lint run

test:
    @go test ./internal/parser/test -v
