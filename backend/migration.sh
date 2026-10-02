#!/bin/bash

# Get the current date and time in the format YYYYMMDDHHMMSS
timestamp=$(date +%Y%m%d%H%M%S)

# Get the name of the migration from the command line argument
name=$1

if [ -z "$name" ]; then
  echo "usage: ./migration.sh <name>   e.g. ./migration.sh create_users"
  exit 1
fi

# Create the filename by concatenating the timestamp and the name
filename="${timestamp}_${name}.go"

# Create the file with a basic structure
echo "package migrations

import (
    \"github.com/go-gormigrate/gormigrate/v2\"
    \"gorm.io/gorm\"
)

func Migration${timestamp}_${name}() *gormigrate.Migration {
    return &gormigrate.Migration{
        ID: \"${timestamp}_${name}\",
        Migrate: func(tx *gorm.DB) error {
            // TODO: Write your migration here
            return nil
        },
        Rollback: func(tx *gorm.DB) error {
            // TODO: Write your rollback here
            return nil
        },
    }
}" > "migrations/$filename"

echo "created migrations/$filename"
echo "now add Migration${timestamp}_${name}() to getMigrations() in migrations/migration.go"
