parse-test:
    @http :8081/parse api_key=='c7uQfLqkT0eRzLFEFp3E' url=='https://dsc.alivetech.org' headless_browser=='false'

format:
    @gofumpt -l -w .
    @goimports -l -w .
    @golines -l -w -m 80 .

test:
    @go test ./internal/parser/test -v