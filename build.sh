#!/bin/bash

set -e

ROOT_DIR=$(dirname "$(realpath "$0")")
APP_NAME=prstats
SOURCE=main.go

APP_BIN="${ROOT_DIR}/${APP_NAME}"
if [ -f ${APP_BIN} ]
then
    echo "Deleting ${APP_BIN}..."
    rm -rfv ${APP_BIN}
fi

echo "Building $APP_NAME..."
go build -o $APP_NAME ${ROOT_DIR}/${SOURCE}

echo "App builded : $APP_NAME"
