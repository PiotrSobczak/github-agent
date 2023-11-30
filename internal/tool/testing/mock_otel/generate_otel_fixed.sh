#!/usr/bin/env bash

cp ./otel.go ./otel_fixed.go
patch otel_fixed.go otel.go.patch
