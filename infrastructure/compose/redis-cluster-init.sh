#!/bin/sh
set -eu

nodes="redis-1:7000 redis-2:7001 redis-3:7002 redis-4:7003 redis-5:7004 redis-6:7005"

for node in $nodes; do
  until redis-cli -h "${node%:*}" -p "${node#*:}" ping >/dev/null 2>&1; do
    sleep 1
  done
done

if redis-cli -h redis-1 -p 7000 cluster info | grep -q 'cluster_state:ok'; then
  echo "cluster already formed"
  exit 0
fi

addrs=""
for node in $nodes; do
  ip=$(getent hosts "${node%:*}" | awk '{print $1}')
  addrs="$addrs $ip:${node#*:}"
done

redis-cli --cluster create $addrs --cluster-replicas 1 --cluster-yes

until redis-cli -h redis-1 -p 7000 cluster info | grep -q 'cluster_state:ok'; do
  sleep 1
done
echo "cluster ready"
