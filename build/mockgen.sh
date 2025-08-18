#!/usr/bin/env bash

# Make sure version matches go.mod
VERSION=v0.6.0
exec go run "go.uber.org/mock/mockgen@$VERSION" -typed "$@"
