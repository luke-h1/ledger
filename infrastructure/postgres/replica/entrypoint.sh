#!/bin/sh
set -eu

until pg_isready -h postgres -U ledger -d ledger >/dev/null 2>&1; do
  sleep 1
done

if [ ! -s "$PGDATA/PG_VERSION" ]; then
  export PGPASSWORD=replicator
  slot_exists=$(psql -h postgres -U replicator -d ledger -tAc "SELECT 1 FROM pg_replication_slots WHERE slot_name = 'replica_1'")
  create_slot="--create-slot"
  [ "$slot_exists" = "1" ] && create_slot=""
  pg_basebackup -h postgres -U replicator -D "$PGDATA" -X stream -R -S replica_1 $create_slot
  chmod 0700 "$PGDATA"
fi

exec postgres
