#!/bin/sh
migrate -path=/migrations -database "${MIGRATE_DATABASE}" "$@"
