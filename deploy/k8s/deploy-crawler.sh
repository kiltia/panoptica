#!/usr/bin/env sh

env=$1
service=$2

if [ "$service" = "simple" ] || [ "$service" = "headless" ]; then
  type="scraper"
else
  type="executor"
fi


for file in deploy/$env.yaml cm/$type.yaml svc/$env.yaml; do
./preprocess.sh crawler/$file crawler/conf/$env/common.env crawler/conf/$env/$service.env \
    | kubectl apply -f - \
    || { echo "Error with file: $file"; exit 1; }
done


if [ "$env" = "prod" ]; then
    ./preprocess.sh crawler/autoscaling.yaml crawler/conf/$env/common.env crawler/conf/$env/$service.env \
        | kubectl apply -f -
fi
