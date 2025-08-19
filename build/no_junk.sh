#!/usr/bin/env bash

VERSION=v0.0.0-20250819005938-8e37416a0dc8
exec go run "gitlab.com/gitlab-org/cluster-integration/remove-junk-from-types-now-9000@$VERSION" "$@"
