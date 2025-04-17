#!/usr/bin/env sh

file=$1

shift
env $(cat $@ | xargs) envsubst < $file -no-unset
