#!/usr/bin/env bash

# Make sure version matches go.mod
VERSION=v0.5.2
exec go run "go.uber.org/mock/mockgen@$VERSION" -typed "$@"
