#!/usr/bin/env bash

VERSION=v0.0.0-20250822064315-c19420349bc1
exec go run "gitlab.com/gitlab-org/cluster-integration/remove-junk-from-types-now-9000@$VERSION" "$@"
