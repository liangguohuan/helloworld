// GraphQL客户端模块
const GraphQL = {
    // 配置
    config: {
        endpoint: '/query',
        headers: {}
    },

    // 初始化
    init() {
        this.updateHeaders();
    },

    // 更新请求头
    updateHeaders() {
        const authHeaders = Auth.getAuthHeaders();
        this.config.headers = {
            ...authHeaders,
            'Content-Type': 'application/json'
        };
    },

    // 执行GraphQL查询
    async query(query, variables = {}) {
        this.updateHeaders();
        
        const apiUrl = Auth.getApiUrl();
        const endpoint = this.config.endpoint;
        
        try {
            const response = await fetch(`${apiUrl}${endpoint}`, {
                method: 'POST',
                headers: this.config.headers,
                body: JSON.stringify({
                    query,
                    variables
                })
            });
            
            const result = await response.json();
            
            if (!response.ok) {
                throw new Error(`HTTP ${response.status}: ${response.statusText}`);
            }
            
            if (result.errors) {
                throw new Error(result.errors[0]?.message || 'GraphQL查询错误');
            }
            
            return result.data;
        } catch (error) {
            console.error('GraphQL查询错误:', error);
            
            // 如果是认证错误，清除认证信息
            if (error.message.includes('401') || error.message.includes('unauthorized')) {
                Auth.clearAuth();
                Auth.showLogin();
            }
            
            throw error;
        }
    },

    // 执行GraphQL变更（mutation）
    async mutate(mutation, variables = {}) {
        return this.query(mutation, variables);
    },

    // 获取用户列表
    async getUsers(page = 1, pageSize = 20, search = '', after = null) {
        const query = `
            query GetUsers($first: Int, $after: Cursor, $where: UserWhereInput) {
                users(first: $first, after: $after, where: $where) {
                    edges {
                        node {
                            id
                            name
                            email
                            createdAt
                            roles
                        }
                        cursor
                    }
                    pageInfo {
                        hasNextPage
                        hasPreviousPage
                        startCursor
                        endCursor
                    }
                    totalCount
                }
            }
        `;
        
        const variables = {
            first: pageSize,
            after: after || undefined,
            where: search ? {
                or: [
                    { nameContains: search },
                    { emailContains: search }
                ]
            } : undefined
        };
        
        return this.query(query, variables);
    },

    // 创建用户
    async createUser(input) {
        const mutation = `
            mutation CreateUser($input: CreateUserInput!) {
                createUser(input: $input) {
                    id
                    name
                    email
                    createdAt
                }
            }
        `;
        
        return this.mutate(mutation, { input });
    },

    // 更新用户
    async updateUser(id, input) {
        const mutation = `
            mutation UpdateUser($id: ID!, $input: UpdateUserInput!) {
                updateUser(id: $id, input: $input) {
                    id
                    name
                    email
                    updatedAt
                }
            }
        `;
        
        return this.mutate(mutation, { id, input });
    },

    // 删除用户
    async deleteUser(id) {
        const mutation = `
            mutation DeleteUser($id: ID!) {
                deleteUser(id: $id)
            }
        `;
        
        return this.mutate(mutation, { id });
    },

    // 获取角色列表
    async getRoles(page = 1, pageSize = 20, search = '') {
        const query = `
            query GetRoles($first: Int, $after: Cursor, $where: RoleWhereInput) {
                roles(first: $first, after: $after, where: $where) {
                    edges {
                        node {
                            id
                            name
                            description
                            createdAt
                        }
                    }
                    pageInfo {
                        hasNextPage
                        hasPreviousPage
                        startCursor
                        endCursor
                    }
                    totalCount
                }
            }
        `;
        
        const variables = {
            first: pageSize,
            where: search ? {
                or: [
                    { nameContains: search },
                    { descriptionContains: search }
                ]
            } : undefined
        };
        
        return this.query(query, variables);
    },

    // 创建角色
    async createRole(input) {
        const mutation = `
            mutation CreateRole($input: CreateRoleInput!) {
                createRole(input: $input) {
                    id
                    name
                    description
                    createdAt
                }
            }
        `;
        
        return this.mutate(mutation, { input });
    },

    // 更新角色
    async updateRole(id, input) {
        const mutation = `
            mutation UpdateRole($id: ID!, $input: UpdateRoleInput!) {
                updateRole(id: $id, input: $input) {
                    id
                    name
                    description
                    updatedAt
                }
            }
        `;
        
        return this.mutate(mutation, { id, input });
    },

    // 删除角色
    async deleteRole(id) {
        const mutation = `
            mutation DeleteRole($id: ID!) {
                deleteRole(id: $id)
            }
        `;
        
        return this.mutate(mutation, { id });
    },

    // 获取公司列表
    async getCompanies(page = 1, pageSize = 20, search = '') {
        const query = `
            query GetCompanies($first: Int, $after: Cursor, $where: CompanyWhereInput) {
                companies(first: $first, after: $after, where: $where) {
                    edges {
                        node {
                            id
                            name
                            createdAt
                            updatedAt
                        }
                    }
                    pageInfo {
                        hasNextPage
                        hasPreviousPage
                        startCursor
                        endCursor
                    }
                    totalCount
                }
            }
        `;
        
        const variables = {
            first: pageSize,
            where: search ? {
                nameContains: search
            } : undefined
        };
        
        return this.query(query, variables);
    },

    // 创建公司
    async createCompany(input) {
        const mutation = `
            mutation CreateCompany($input: CreateCompanyInput!) {
                createCompany(input: $input) {
                    id
                    name
                    createdAt
                }
            }
        `;
        
        return this.mutate(mutation, { input });
    },

    // 更新公司
    async updateCompany(id, input) {
        const mutation = `
            mutation UpdateCompany($id: ID!, $input: UpdateCompanyInput!) {
                updateCompany(id: $id, input: $input) {
                    id
                    name
                    updatedAt
                }
            }
        `;
        
        return this.mutate(mutation, { id, input });
    },

    // 删除公司
    async deleteCompany(id) {
        const mutation = `
            mutation DeleteCompany($id: ID!) {
                deleteCompany(id: $id)
            }
        `;
        
        return this.mutate(mutation, { id });
    },

    // 获取统计数据
    async getStats() {
        try {
            // 并行获取所有统计数据
            const [usersData, rolesData, companiesData] = await Promise.all([
                this.getUsers(1, 1, '').catch(() => ({ users: { totalCount: 0 } })),
                this.getRoles(1, 1, '').catch(() => ({ roles: { totalCount: 0 } })),
                this.getCompanies(1, 1, '').catch(() => ({ companies: { totalCount: 0 } }))
            ]);
            
            return {
                users: usersData.users?.totalCount || 0,
                roles: rolesData.roles?.totalCount || 0,
                companies: companiesData.companies?.totalCount || 0,
                policies: 0 // 需要额外的查询来获取策略数量
            };
        } catch (error) {
            console.error('获取统计数据错误:', error);
            return {
                users: 0,
                roles: 0,
                companies: 0,
                policies: 0
            };
        }
    },

    // 获取用户角色
    async getUserRoles(userId) {
        const query = `
            query GetUserRoles($userId: String!) {
                getUserRoles(userId: $userId)
            }
        `;
        
        try {
            const data = await this.query(query, { userId });
            return data.getUserRoles || [];
        } catch (error) {
            console.error('获取用户角色错误:', error);
            return [];
        }
    },

    // 批量获取用户角色
    async getUsersRoles(userIds) {
        const query = `
            query GetUsersRoles($userIds: [String!]!) {
                getUsersRoles(userIds: $userIds) {
                    userId
                    roles
                }
            }
        `;
        
        try {
            const data = await this.query(query, { userIds });
            return data.getUsersRoles || [];
        } catch (error) {
            console.error('批量获取用户角色错误:', error);
            return [];
        }
    },

    // 添加用户角色
    async addUserRole(userId, role) {
        const mutation = `
            mutation AddUserRole($userId: String!, $role: String!) {
                addUserRole(userId: $userId, role: $role)
            }
        `;
        
        try {
            const data = await this.mutate(mutation, { userId, role });
            return { success: data.addUserRole };
        } catch (error) {
            console.error('添加用户角色错误:', error);
            throw error;
        }
    },

    // 删除用户角色
    async deleteUserRole(userId, role) {
        const mutation = `
            mutation DeleteUserRole($userId: String!, $role: String!) {
                deleteUserRole(userId: $userId, role: $role)
            }
        `;
        
        try {
            const data = await this.mutate(mutation, { userId, role });
            return { success: data.deleteUserRole };
        } catch (error) {
            console.error('删除用户角色错误:', error);
            throw error;
        }
    },

    // 获取文章列表
    async getArticles(page = 1, pageSize = 20, where = {}, after = null) {
        const query = `
            query GetArticles($first: Int, $after: Cursor, $where: ArticleWhereInput) {
                articles(first: $first, after: $after, where: $where) {
                    edges {
                        node {
                            id
                            title
                            content
                            summary
                            coverImage
                            authorID
                            category
                            tags
                            status
                            publishedAt
                            createdAt
                            updatedAt
                            author {
                                id
                                name
                                email
                            }
                        }
                        cursor
                    }
                    pageInfo {
                        hasNextPage
                        hasPreviousPage
                        startCursor
                        endCursor
                    }
                    totalCount
                }
            }
        `;
        
        const variables = {
            first: pageSize,
            after: after || undefined,
            where: Object.keys(where).length > 0 ? where : undefined
        };
        
        return this.query(query, variables);
    },

    // 创建文章
    async createArticle(input) {
        const mutation = `
            mutation CreateArticle($input: CreateArticleInput!) {
                createArticle(input: $input) {
                    id
                    title
                    content
                    summary
                    coverImage
                    authorID
                    category
                    tags
                    status
                    publishedAt
                    createdAt
                    updatedAt
                }
            }
        `;
        
        return this.mutate(mutation, { input });
    },

    // 更新文章
    async updateArticle(id, input) {
        const mutation = `
            mutation UpdateArticle($id: ID!, $input: UpdateArticleInput!) {
                updateArticle(id: $id, input: $input) {
                    id
                    title
                    content
                    summary
                    coverImage
                    authorID
                    category
                    tags
                    status
                    publishedAt
                    updatedAt
                }
            }
        `;
        
        return this.mutate(mutation, { id, input });
    },

    // 删除文章
    async deleteArticle(id) {
        const mutation = `
            mutation DeleteArticle($id: ID!) {
                deleteArticle(id: $id)
            }
        `;
        
        return this.mutate(mutation, { id });
    },

    // 发布文章
    async publishArticle(id) {
        const mutation = `
            mutation PublishArticle($id: ID!) {
                publishArticle(id: $id) {
                    id
                    title
                    status
                    publishedAt
                    updatedAt
                }
            }
        `;
        
        return this.mutate(mutation, { id });
    },

    // 取消发布文章
    async unpublishArticle(id) {
        const mutation = `
            mutation UnpublishArticle($id: ID!) {
                unpublishArticle(id: $id) {
                    id
                    title
                    status
                    publishedAt
                    updatedAt
                }
            }
        `;
        
        return this.mutate(mutation, { id });
    },

    // 获取文章详情
    async getArticle(id) {
        const query = `
            query GetArticle($id: ID!) {
                article(id: $id) {
                    id
                    title
                    content
                    summary
                    coverImage
                    authorID
                    category
                    tags
                    status
                    publishedAt
                    createdAt
                    updatedAt
                    author {
                        id
                        name
                        email
                    }
                }
            }
        `;
        
        return this.query(query, { id });
    },

    // 获取作者的文章列表
    async getArticlesByAuthor(authorId, status = null) {
        const query = `
            query GetArticlesByAuthor($authorId: ID!, $status: ArticleStatus) {
                articlesByAuthor(authorId: $authorId, status: $status) {
                    id
                    title
                    content
                    summary
                    coverImage
                    authorID
                    category
                    tags
                    status
                    publishedAt
                    createdAt
                    updatedAt
                }
            }
        `;
        
        return this.query(query, { authorId, status });
    }
};

// 初始化GraphQL模块
document.addEventListener('DOMContentLoaded', () => {
    GraphQL.init();
});
