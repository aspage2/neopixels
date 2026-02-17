#!/usr/bin/env bash
set -e

TARGET="arm-linux-musleabihf"

# Zig toolchain
export CC="zig cc -target $TARGET -mcpu=arm1176jzf_s -mfpu=vfp -mfloat-abi=hard"
export CXX="zig c++ -target $TARGET -mcpu=arm1176jzf_s -mfpu=vfp -mfloat-abi=hard"

# Enable cgo
export CGO_ENABLED=1

GOOS=linux GOARCH=arm GOARM=6 \
go build -v \
  -o server-arm \
  --ldflags='-linkmode external -extldflags "-static"' \
  ./server

