-- 创建 ent_types 表用于支持 Relay Node 查询
-- 这个表用于将全局 ID 映射到具体的实体类型

CREATE TABLE IF NOT EXISTS ent_types (
    id INTEGER PRIMARY KEY,
    type VARCHAR(255) NOT NULL
);

-- 插入实体类型映射
-- ID 0-999: User
-- ID 1000-1999: Company
-- ID 2000-2999: Role
INSERT INTO ent_types (id, type) VALUES 
    (0, 'users'),
    (1, 'companies'),
    (2, 'roles')
ON CONFLICT (id) DO NOTHING;

-- 查看表内容
SELECT * FROM ent_types;
