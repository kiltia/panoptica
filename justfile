# Sanity checks

host := '127.0.0.1'
port := '8012'
url := 'https://apple.com'
force_refresh := 'true'
headless_browser := 'smart'
mode := 'llm'
polite := 'false'


parse-test:
    http GET {{host}}:{{port}}/parse \
        api_key=='4f2d3ae6-8285-4e1b-be15-1204ed692e13' \
        url=='{{url}}' \
        headless_browser=={{headless_browser}} \
        force_refresh=={{force_refresh}} \
        mode=={{mode}} \
        polite=={{polite}}

llm-test:
    http POST {{host}}:{{port}}/parse \
        api_key=='4f2d3ae6-8285-4e1b-be15-1204ed692e13' \
        url=='{{url}}' \
        headless_browser=={{headless_browser}} \
        force_refresh=={{force_refresh}} \
        mode==llm \
        max_useful_urls==20 \
        depth==3 \
        polite=={{polite}} < examples/llm.json

table-test:
    http :8010/table \
        api_key=='4f2d3ae6-8285-4e1b-be15-1204ed692e13' \
        url=='https://pl.wikipedia.org/wiki/Energetyka_wiatrowa_w_Polsce' \
        headless_browser==false \
        force_refresh==true

delay-test:
    http :8010/delay \
        api_key=='4f2d3ae6-8285-4e1b-be15-1204ed692e13' \
        seconds==5

# Linters & Formatters

format:
    go tool goimports -l -w cmd internal pkg tests
    go tool gofumpt -l -w cmd internal pkg tests
    go tool golines -w -m 80 cmd internal pkg tests

check-format:
    go tool goimports -d cmd internal pkg
    go tool gofumpt -d cmd internal pkg
    go tool golines --dry-run -m 80 cmd internal pkg

lint:
    @golangci-lint run ./cmd/... ./internal/... ./pkg/...

gen-docs:
    swag init \
        -d ./cmd/scraper,./pkg/  --parseInternal \
        -o ./docs/v1/scraper \
        --packageName scraperdocs \
        --parseDependency \
        --parseInternal
    swag init \
        -d ./cmd/executor,./pkg/ \
        -o ./docs/v1/executor \
        --packageName executordocs \
        --parseDependency \
        --parseInternal

format-docs:
    swag fmt \
        -d ./cmd/scraper/handlers/,./cmd/executor/handlers,./pkg/server/handlers

pre-commit: format format-docs gen-docs

# Tests

test:
    go test ./cmd/... ./internal/... ./pkg/... -v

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


k8s-apply ENV="dev" TYPE="simple" K8S_DIR="deploy/k8s":
     cd {{K8S_DIR}} && ./deploy-crawler.sh {{ENV}} {{TYPE}}

k8s-apply-mongo ENV="dev" K8S_DIR="deploy/k8s":
    cd {{K8S_DIR}} && ./deploy-mongo.sh {{ENV}}

add-acl:
    redis-cli -h 10.101.0.13 acl setuser orb on ">Z6Z7siHXdVRI15hRH036pEjKqHVvHnUadihqbJLcH0k=" allchannels allkeys allcommands
