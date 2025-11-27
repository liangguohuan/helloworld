#!/bin/bash

# 为用户 hanson 创建超级管理员角色的脚本
# 使用方法: ./setup_admin.sh <JWT_TOKEN>

if [ -z "$1" ]; then
    echo "错误: 请提供 JWT token"
    echo "使用方法: $0 <JWT_TOKEN>"
    echo ""
    echo "示例:"
    echo "  $0 eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
    exit 1
fi

TOKEN="$1"
API_URL="http://localhost:8000"

echo "=== 为用户 hanson 设置超级管理员权限 ==="
echo ""

# 1. 获取 hanson 的用户 ID
echo "1. 查找用户 hanson..."
USERS_RESPONSE=$(curl -s -H "Authorization: Bearer $TOKEN" "$API_URL/v1/users")
HANSON_ID=$(echo "$USERS_RESPONSE" | python3 -c "
import sys, json
try:
    data = json.load(sys.stdin)
    users = data.get('data', {}).get('results', [])
    hanson = next((u for u in users if u.get('name') == 'hanson'), None)
    if hanson:
        print(hanson['id'])
    else:
        print('NOT_FOUND')
except:
    print('ERROR')
")

if [ "$HANSON_ID" = "NOT_FOUND" ]; then
    echo "错误: 未找到用户 hanson"
    exit 1
elif [ "$HANSON_ID" = "ERROR" ]; then
    echo "错误: 无法解析用户数据，请检查 JWT token 是否有效"
    exit 1
fi

echo "   找到用户: hanson (ID: $HANSON_ID)"
echo ""

# 2. 为 hanson 添加 admin 角色
echo "2. 为用户 hanson 添加 admin 角色..."
ROLE_RESPONSE=$(curl -s -X POST \
    -H "Authorization: Bearer $TOKEN" \
    -H "Content-Type: application/json" \
    -d "{\"user_id\":\"$HANSON_ID\",\"role\":\"admin\"}" \
    "$API_URL/v1/permissions/roles")

if echo "$ROLE_RESPONSE" | grep -q "success\|data"; then
    echo "   ✓ 成功添加 admin 角色"
else
    echo "   ✗ 添加角色失败: $ROLE_RESPONSE"
fi
echo ""

# 3. 创建 admin 角色的通配符策略（允许访问所有 API）
echo "3. 创建 admin 角色的访问策略..."

# 为所有主要的 API 端点创建策略
APIS=(
    "/api.user.v1.User/*"
    "/api.user.v1.Company/*"
    "/api.user.v1.Permission/*"
)

for api in "${APIS[@]}"; do
    echo "   添加策略: admin -> $api"
    POLICY_RESPONSE=$(curl -s -X POST \
        -H "Authorization: Bearer $TOKEN" \
        -H "Content-Type: application/json" \
        -d "{\"subject\":\"admin\",\"object\":\"$api\",\"action\":\"access\"}" \
        "$API_URL/v1/permissions/policies")
    
    if echo "$POLICY_RESPONSE" | grep -q "success\|data"; then
        echo "   ✓ 策略添加成功"
    else
        echo "   ✗ 策略添加失败: $POLICY_RESPONSE"
    fi
done

echo ""
echo "=== 设置完成 ==="
echo ""
echo "用户 hanson 现在拥有 admin 角色，可以访问所有 API"
echo ""
echo "验证方法:"
echo "  curl -H \"Authorization: Bearer \$TOKEN\" $API_URL/v1/permissions/roles/$HANSON_ID"
