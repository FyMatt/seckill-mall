#!/bin/bash
echo "=== 1. 清空 Redis ==="
redis-cli -a 123qwe FLUSHDB

echo "=== 2. 清空 MySQL ==="
mysql -uroot -p123qwe seckill_mall -e "
SET FOREIGN_KEY_CHECKS = 0;
TRUNCATE TABLE t_order;
TRUNCATE TABLE t_user;
TRUNCATE TABLE t_user_address;
TRUNCATE TABLE t_admin_role;
TRUNCATE TABLE t_role_permission;
SET FOREIGN_KEY_CHECKS = 1;
"

echo "=== 3. 请手动重启 Go 服务，然后按任意键继续... ==="
read -n 1 -s

echo "=== 4. 预热并上线活动 ==="
ADMIN_TOKEN=$(curl -s -X POST http://127.0.0.1:8080/admin/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"123456"}' | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

curl -X POST http://127.0.0.1:8080/admin/v1/seckill/warmup \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d '{"id": 2}'

echo ""

curl -X POST http://127.0.0.1:8080/admin/v1/seckill/online \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d '{"id": 2}'

echo ""
echo "=== 完成！现在可以运行 k6 压测了 ==="