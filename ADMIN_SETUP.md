# 为用户 hanson 设置超级管理员角色

## 方法 1: 使用提供的脚本（推荐）

我创建了一个自动化脚本 `setup_admin.sh` 来完成所有设置。

### 使用步骤：

1. **获取 JWT Token**
   ```bash
   # 使用 hanson 的账号登录获取 token，或使用管理员账号的 token
   curl -X POST http://localhost:8000/v1/users/login \
     -H "Content-Type: application/json" \
     -d '{"email":"hanson@gmail.com","password":"your_password"}'
   ```

2. **运行脚本**
   ```bash
   ./setup_admin.sh <YOUR_JWT_TOKEN>
   ```

脚本会自动：
- 查找用户 hanson 的 ID
- 为 hanson 添加 `admin` 角色
- 创建 admin 角色的通配符策略，允许访问所有 API

## 方法 2: 使用 Casbin Web UI

1. 打开 `app/user/web/casbin-ui.html`
2. 输入 JWT token
3. 在 "Users & Roles" 标签页：
   - 找到用户 hanson
   - 在 "Add Role to User" 部分输入：
     - User ID: `15` (hanson 的 ID)
     - Role Name: `admin`
   - 点击 "Add Role"

4. 在 "Policies" 标签页添加以下策略：
   - Subject: `admin`
   - Object: `/api.user.v1.User/*`
   - Action: `access`
   
   重复添加：
   - Object: `/api.user.v1.Company/*`
   - Object: `/api.user.v1.Permission/*`

## 方法 3: 手动使用 curl 命令

```bash
# 设置你的 token
TOKEN="your_jwt_token_here"

# 1. 为 hanson (ID: 15) 添加 admin 角色
curl -X POST http://localhost:8000/v1/permissions/roles \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"user_id":"15","role":"admin"}'

# 2. 创建 admin 角色的策略
curl -X POST http://localhost:8000/v1/permissions/policies \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"subject":"admin","object":"/api.user.v1.User/*","action":"access"}'

curl -X POST http://localhost:8000/v1/permissions/policies \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"subject":"admin","object":"/api.user.v1.Company/*","action":"access"}'

curl -X POST http://localhost:8000/v1/permissions/policies \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"subject":"admin","object":"/api.user.v1.Permission/*","action":"access"}'
```

## 验证

设置完成后，验证 hanson 的权限：

```bash
# 查看 hanson 的角色
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8000/v1/permissions/roles/15

# 查看所有策略
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8000/v1/permissions/policies
```

## 注意事项

> [!IMPORTANT]
> - 用户 hanson 的 ID 是 `15`（根据之前的用户列表）
> - `admin` 角色拥有访问所有 API 的权限
> - 通配符 `*` 表示匹配该路径下的所有操作
> - 确保使用有效的 JWT token 进行操作
