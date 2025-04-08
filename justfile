# Sanity checks

host := 'localhost'
port := '8012'
url := 'dsc.alivetech.org'
force_refresh := 'false'
headless_browser := 'false'

parse-test:
    http {{host}}:{{port}}/parse \
        api_key=='4f2d3ae6-8285-4e1b-be15-1204ed692e13' \
        url=='{{url}}' \
        headless_browser=={{headless_browser}} \
        force_refresh=={{force_refresh}}

table-test:
    @http :8010/table \
        api_key=='4f2d3ae6-8285-4e1b-be15-1204ed692e13' \
        url=='https://pl.wikipedia.org/wiki/Energetyka_wiatrowa_w_Polsce' \
        headless_browser==false \
        force_refresh==true

delay-test:
    @http :8010/delay \
        api_key=='4f2d3ae6-8285-4e1b-be15-1204ed692e13' \
        seconds==5

# Linters & Formatters

format:
    @goimports -l -w cmd internal pkg tests
    @gofumpt -l -w cmd internal pkg tests
    @golines -w -m 80 cmd internal pkg tests

check-format:
    @goimports -d cmd internal pkg
    @gofumpt -d cmd internal pkg
    @golines --dry-run -m 80 cmd internal pkg

lint:
    @golangci-lint run ./cmd/... ./internal/... ./pkg/...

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

pre-commit: format format-docs gen-docs

# Tests

test:
    @go test ./cmd/... ./internal/... ./pkg/... -v

# Hooks

pre-commit-checks: check-format lint test

update-tag:
    #!/bin/bash
    git_hash=$(git rev-parse --short HEAD)
    release_date=$(date +"%Y-%m-%d")
    sed -i.back "/GIT_HASH/d" .env
    sed -i.back "/RELEASE/d" .env
    echo "GIT_HASH=${git_hash}" | tee -a .env
    echo "RELEASE=${release_date}:${git_hash}" | tee -a .env

setup-hooks:
    #!/bin/bash
    if [ -f .git/hooks/post-merge ]; then
        sed -i "/just update-tag/d" .git/hooks/post-merge
    fi
    echo "just update-tag" | tee -a .git/hooks/post-merge > /dev/null

    if [ -f .git/hooks/post-commit ]; then
        sed -i "/just update-tag/d" .git/hooks/post-commit
    fi
    echo "just update-tag" | tee -a .git/hooks/post-commit > /dev/null

    if [ -f .git/hooks/pre-commit ]; then
        sed -i "/just pre-commit-checks/d" .git/hooks/pre-commit
    fi
    echo "just pre-commit-checks" | tee -a .git/hooks/pre-commit > /dev/null

    chmod u+x .git/hooks/post-merge
    chmod u+x .git/hooks/post-commit
    chmod u+x .git/hooks/pre-commit

# Deployment

build: update-tag
    docker compose --env-file .env -f deploy/compose.prod.yml build
    docker compose --env-file .env -f deploy/compose.prod.yml push

apply:
    kubectl apply -f deploy/gcp/namespace.yaml
    kubectl apply -f deploy/gcp/prod

delete:
    kubectl delete -f deploy/gcp/prod

redeploy:
    kubectl rollout restart -n crawler deployment/crawler

mongo-apply:
    kubectl apply -f deploy/gcp/opt/mongo

mongo-delete:
    kubectl delete -f deploy/gcp/opt/mongo

dev-build: update-tag
    docker compose --env-file .env -f deploy/compose.dev.yml build

dev-apply:
    kubectl apply -f deploy/gcp/dev

dev-delete:
    kubectl delete -f deploy/gcp/dev

dev-mongo-apply:
    kubectl apply -f deploy/gcp/opt/mongo/dev
    kubectl apply -f deploy/gcp/opt/mongo

dev-mongo-delete:
    kubectl delete -f deploy/gcp/opt/mongo/dev
    kubectl delete -f deploy/gcp/opt/mongo
