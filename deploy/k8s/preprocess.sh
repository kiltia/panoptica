#!/usr/bin/env sh

file=$1

shift
env $(cat $@ | xargs) go tool envsubst < $file -no-unset
