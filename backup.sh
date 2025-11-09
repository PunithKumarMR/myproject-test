#!/bin/bash
# backup.sh - backup a folder with reason and date

# Usage check
if [ $# -lt 2 ]; then
    echo "Usage: $0 <folder_to_backup> <reason>"
    exit 1
fi

SOURCE_FOLDER=$1
REASON=$2
BACKUP_DIR=./backups

# Create backup directory if it doesn't exist
mkdir -p "$BACKUP_DIR"

# Create backup file name with date
DATE=$(date +%F_%H-%M-%S)
BACKUP_FILE="${BACKUP_DIR}/${REASON}_backup_${DATE}.tar.gz"

# Perform backup
tar -czvf "$BACKUP_FILE" "$SOURCE_FOLDER"

echo "Backup completed: $BACKUP_FILE"

