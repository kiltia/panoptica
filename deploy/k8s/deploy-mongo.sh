#!/usr/bin/env sh

env=$1

for file in statefulset.yaml cm.yaml $env/svc.yaml; do
./preprocess.sh mongo/$file mongo/conf/common.env mongo/conf/$env.env \
    | kubectl apply -f - \
    || { echo "Error with file: $file"; exit 1; }
done

if [ "$env" = "dev" ]; then
    ./preprocess.sh mongo/secret.yaml mongo/conf/common.env mongo/conf/dev.env \
        | kubectl apply -f -
fi
