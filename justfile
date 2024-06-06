format:
    @gofumpt -l -w .
    @goimports -l -w .
    @golines -l -w -m 80 .

test:
    @go test ./internal/parser/test -v