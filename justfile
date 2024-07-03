parse-test:
    @http :8010/parse api_key=='4f2d3ae6-8285-4e1b-be15-1204ed692e13' url=='https://www.servicenow.com/community/developer-forum/how-to-get-set-cookies-for-rest-api/m-p/2142998' headless_browser==0 force_refresh==true

format:
    @goimports -l -w cmd internal
    @gofumpt -l -w cmd internal
    @golines -w -m 80 cmd internal

check-format:
    @goimports -d cmd internal
    @gofumpt -d cmd internal
    @golines --dry-run -m 80 cmd internal

lint:
    @golangci-lint run

test:
    @go test ./internal/parser/test -v
