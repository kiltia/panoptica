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

preprocess-k8s CMD FILE_PATH *PATHS:
    env $(cat {{PATHS}} | xargs) envsubst < {{FILE_PATH}} | kubectl {{CMD}} -f -


k8s-apply ENV="dev" TYPE="simple" K8S_DIR="deploy/k8s/crawler":
    #!/usr/bin/env bash
    set -euxo pipefail

    spec={{K8S_DIR}}/conf/{{ENV}}//{{TYPE}}.env
    common={{K8S_DIR}}/conf/{{ENV}}/common.env

    if [[ "{{TYPE}}" == "executor" ]]; then
        t=executor
    else
        t=scraper
    fi

    just preprocess-k8s "apply" "{{K8S_DIR}}/namespace.yaml" $spec $common
    just preprocess-k8s "apply" "{{K8S_DIR}}/cm/$t.yaml" $spec $common
    just preprocess-k8s "apply" "{{K8S_DIR}}/secret.yaml" $spec $common
    just preprocess-k8s "apply" "{{K8S_DIR}}/deploy.yaml" $spec $common
    just preprocess-k8s "apply" "{{K8S_DIR}}/svc/{{ENV}}.yaml" $spec $common

k8s-delete ENV="dev" TYPE="simple" K8S_DIR="deploy/k8s/crawler":
    #!/usr/bin/env bash
    set -euxo pipefail

    spec={{K8S_DIR}}/conf/{{ENV}}/{{TYPE}}.env
    common={{K8S_DIR}}/conf/{{ENV}}/common.env

    if [[ "{{TYPE}}" == "executor" ]]; then
        t=executor
    else
        t=scraper
    fi

    just preprocess-k8s "delete" "{{K8S_DIR}}/cm/$t.yaml" $spec $common
    just preprocess-k8s "delete" "{{K8S_DIR}}/secret.yaml" $spec $common
    just preprocess-k8s "delete" "{{K8S_DIR}}/deploy.yaml" $spec $common
    just preprocess-k8s "delete" "{{K8S_DIR}}/svc/{{ENV}}.yaml" $spec $common

k8s-mongo-apply ENV="dev" K8S_DIR="deploy/k8s":
    #!/usr/bin/env bash
    set -euxo pipefail

    common="deploy/k8s/mongo/conf/common.env"
    spec="deploy/k8s/mongo/conf/{{ENV}}.env"

    if [[ "{{ENV}}" == "dev" ]]; then
        just preprocess-k8s "apply" "{{K8S_DIR}}/mongo/dev/sc.yaml" $spec $common
        just preprocess-k8s "apply" "{{K8S_DIR}}/mongo/dev/pv.yaml" $spec $common
    fi

    just preprocess-k8s "apply" "{{K8S_DIR}}/mongo/cm.yaml" $spec $common
    just preprocess-k8s "apply" "{{K8S_DIR}}/mongo/secret.yaml" $spec $common
    just preprocess-k8s "apply" "{{K8S_DIR}}/mongo/pvc.yaml" $spec $common
    just preprocess-k8s "apply" "{{K8S_DIR}}/mongo/statefulset.yaml" $spec $common
    just preprocess-k8s "apply" "{{K8S_DIR}}/mongo/svc/{{ENV}}.yaml" $spec $common

k8s-mongo-delete ENV="dev" K8S_DIR="deploy/k8s":
    #!/usr/bin/env bash
    set -euxo pipefail

    common="deploy/k8s/mongo/conf/common.env"
    spec="deploy/k8s/mongo/conf/{{ENV}}.env"

    if [[ "{{ENV}}" == "dev" ]]; then
        just preprocess-k8s "apply" "{{K8S_DIR}}/mongo/dev/sc.yaml" $spec $common
        just preprocess-k8s "apply" "{{K8S_DIR}}/mongo/dev/pv.yaml" $spec $common
    fi

    just preprocess-k8s "delete" "{{K8S_DIR}}/mongo/cm.yaml" $spec $common
    just preprocess-k8s "delete" "{{K8S_DIR}}/mongo/secret.yaml" $spec $common
    just preprocess-k8s "delete" "{{K8S_DIR}}/mongo/pvc.yaml" $spec $common
    just preprocess-k8s "delete" "{{K8S_DIR}}/mongo/statefulset.yaml" $spec $common
    just preprocess-k8s "delete" "{{K8S_DIR}}/mongo/svc/{{ENV}}.yaml" $spec $common
