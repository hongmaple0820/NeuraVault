#!/bin/bash

echo "测试 NeuraVault API..."

BASE_URL="http://localhost:8080/api/v1"

# 1. 健康检查
echo -e "\n=== 健康检查 ==="
curl -s ${BASE_URL}/health | jq .

# 2. 用户注册
echo -e "\n=== 用户注册 ==="
REGISTER_RESPONSE=$(curl -s -X POST ${BASE_URL}/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }')
echo $REGISTER_RESPONSE | jq .

TOKEN=$(echo $REGISTER_RESPONSE | jq -r '.data.token')
echo "Token: $TOKEN"

# 3. 用户登录
echo -e "\n=== 用户登录 ==="
LOGIN_RESPONSE=$(curl -s -X POST ${BASE_URL}/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }')
echo $LOGIN_RESPONSE | jq .

# 4. 获取个人信息
echo -e "\n=== 获取个人信息 ==="
curl -s ${BASE_URL}/users/profile \
  -H "Authorization: Bearer $TOKEN" | jq .

echo -e "\n=== 测试完成 ==="
