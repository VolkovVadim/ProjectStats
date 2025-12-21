#!/bin/bash

set -e

ROOT_DIR=$(dirname "$(realpath "$0")")
APP_NAME=prstats
SOURCE=main.go

echo "Building $APP_NAME..."
go build -o $APP_NAME ${ROOT_DIR}/${SOURCE}

echo "App builded : $APP_NAME"
