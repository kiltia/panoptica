#!/bin/sh

goimports -w .
gofumpt -w .
golines -w -m 79 .
