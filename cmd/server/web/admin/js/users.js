// 用户管理模块
const Users = {
    // 状态
    state: {
        currentPage: 1,
        pageSize: 10,
        search: '',
        total: 0,
        users: [],
        pageCursors: {} // 存储每页的起始游标: {1: null, 2: 'cursor1', 3: 'cursor2', ...}
    },

    // 初始化
    init() {
        if (this.initialized) return;
        
        // 初始化防抖搜索函数
        if (typeof Utils !== 'undefined' && typeof Utils.debounce === 'function') {
            this.debouncedSearch = Utils.debounce(function() {
                this.state.currentPage = 1;
                this.state.pageCursors = {}; // 清空游标缓存
                this.loadUsers();
            }.bind(this), 300);
        } else {
            // 如果Utils未定义，使用简单的防抖实现
            this.debouncedSearch = this.debounce(function() {
                this.state.currentPage = 1;
                this.state.pageCursors = {}; // 清空游标缓存
                this.loadUsers();
            }.bind(this), 300);
        }
        
        this.bindEvents();
        this.initialized = true;
    },
    
    // 简单的防抖实现（备用）
    debounce(func, wait) {
        let timeout;
        return function executedFunction(...args) {
            const later = () => {
                clearTimeout(timeout);
                func.apply(this, args);
            };
            clearTimeout(timeout);
            timeout = setTimeout(later, wait);
        };
    },

    // 绑定事件
    bindEvents() {
        // 防止重复绑定事件
        if (this.eventsBound) {
            return;
        }
        
        // 添加用户按钮
        const addUserBtn = document.getElementById('add-user-btn');
        if (addUserBtn) {
            addUserBtn.addEventListener('click', () => this.showAddModal());
        }
        
        // 搜索输入
        const userSearch = document.getElementById('user-search');
        if (userSearch) {
            userSearch.addEventListener('input', (e) => {
                this.state.search = e.target.value;
                this.debouncedSearch();
            });
        }
        
        // 分页按钮
        const usersPrev = document.getElementById('users-prev');
        if (usersPrev) {
            usersPrev.addEventListener('click', () => this.prevPage());
        }
        
        const usersNext = document.getElementById('users-next');
        if (usersNext) {
            usersNext.addEventListener('click', () => this.nextPage());
        }
        
        // 分页大小
        const usersPageSize = document.getElementById('users-page-size');
        if (usersPageSize) {
            usersPageSize.addEventListener('change', (e) => {
                this.state.pageSize = parseInt(e.target.value);
                this.state.currentPage = 1;
                this.state.pageCursors = {}; // 清空游标缓存
                this.loadUsers();
            });
        }
        
        // 页面切换时加载用户 - 使用一次性事件监听器
        const pageChangedHandler = (e) => {
            if (e.detail.page === 'users') {
                this.loadUsers();
            }
        };
        
        // 移除之前的事件监听器（如果存在）
        if (this.pageChangedHandler) {
            document.removeEventListener('pageChanged', this.pageChangedHandler);
        }
        
        // 保存事件处理器引用以便后续移除
        this.pageChangedHandler = pageChangedHandler;
        document.addEventListener('pageChanged', pageChangedHandler);
        
        this.eventsBound = true;
    },

    // 防抖搜索
    debouncedSearch: null,

    // 加载用户
    async loadUsers() {
        // 防止重复加载
        if (this.loading) {
            return;
        }
        
        this.loading = true;
        
        try {
            this.showLoading();
            
            // 获取当前页的游标
            const after = this.state.pageCursors[this.state.currentPage] || null;
            
            const data = await GraphQL.getUsers(
                this.state.currentPage,
                this.state.pageSize,
                this.state.search,
                after
            );
            
            this.state.users = data.users?.edges?.map(edge => edge.node) || [];
            this.state.total = data.users?.totalCount || 0;
            
            // 更新游标映射
            if (data.users?.edges?.length > 0) {
                // 当前页的起始游标（已经使用）
                // 下一页的起始游标是当前页最后一条记录的游标
                const lastEdge = data.users.edges[data.users.edges.length - 1];
                this.state.pageCursors[this.state.currentPage + 1] = lastEdge.cursor;
                
                // 如果这是第一页，确保第一页的游标是null
                if (this.state.currentPage === 1) {
                    this.state.pageCursors[1] = null;
                }
            }
            
            await this.renderUsers();
            this.updatePagination();
            
        } catch (error) {
            this.showError('加载用户失败');
        } finally {
            this.loading = false;
            this.hideLoading();
        }
    },

    // 渲染用户表格
    async renderUsers() {
        const tbody = document.getElementById('users-table-body');
        tbody.innerHTML = '';
        
        if (this.state.users.length === 0) {
            tbody.innerHTML = `
                <tr>
                    <td colspan="6" style="text-align: center; padding: 40px;">
                        ${this.state.search ? '未找到匹配的用户' : '暂无用户数据'}
                    </td>
                </tr>
            `;
            return;
        }
        
        // 渲染每一行
        this.state.users.forEach(user => {
            const tr = document.createElement('tr');
            const roles = user.roles || [];
            
            tr.innerHTML = `
                <td>${user.id}</td>
                <td>${user.name || 'N/A'}</td>
                <td>${user.email || 'N/A'}</td>
                <td>
                    ${roles.map(role => `<span class="badge">${role}</span>`).join('') || '<span style="opacity: 0.5;">无角色</span>'}
                </td>
                <td>${new Date(user.createdAt).toLocaleDateString()}</td>
                <td>
                    <div class="table-actions">
                        <button class="action-btn edit" onclick="Users.showEditModal('${user.id}')">
                            <i class="fas fa-edit"></i> 编辑
                        </button>
                        <button class="action-btn delete" onclick="Users.deleteUser('${user.id}')">
                            <i class="fas fa-trash"></i> 删除
                        </button>
                        <button class="action-btn" onclick="Users.showRoleModal('${user.id}')" style="background: #dbeafe; color: #1d4ed8;">
                            <i class="fas fa-user-tag"></i> 角色
                        </button>
                    </div>
                </td>
            `;
            
            tbody.appendChild(tr);
        });
    },

    // 更新分页信息
    updatePagination() {
        const totalPages = Math.ceil(this.state.total / this.state.pageSize) || 1;
        
        document.getElementById('users-page-info').textContent = 
            `第${this.state.currentPage}页，共${totalPages}页`;
        
        document.getElementById('users-prev').disabled = this.state.currentPage <= 1;
        document.getElementById('users-next').disabled = this.state.currentPage >= totalPages;
    },

    // 上一页
    prevPage() {
        if (this.state.currentPage > 1) {
            this.state.currentPage--;
            this.loadUsers();
        }
    },

    // 下一页
    nextPage() {
        const totalPages = Math.ceil(this.state.total / this.state.pageSize) || 1;
        if (this.state.currentPage < totalPages) {
            this.state.currentPage++;
            this.loadUsers();
        }
    },

    // 显示添加模态框
    showAddModal() {
        // 检查Modal模块是否已加载
        if (typeof Modal === 'undefined') {
            console.error('Modal模块未加载');
            alert('系统模块未完全加载，请刷新页面重试');
            return;
        }
        
        try {
            const modal = Modal.create({
                title: '添加用户',
                body: `
                    <div class="form-group">
                        <label>姓名</label>
                        <input type="text" id="user-name" placeholder="请输入姓名">
                    </div>
                    <div class="form-group">
                        <label>邮箱</label>
                        <input type="email" id="user-email" placeholder="请输入邮箱">
                    </div>
                    <div class="form-group">
                        <label>密码</label>
                        <input type="password" id="user-password" placeholder="请输入密码">
                    </div>
                    <div class="form-group">
                        <label>确认密码</label>
                        <input type="password" id="user-password-confirm" placeholder="请再次输入密码">
                    </div>
                `,
                onConfirm: () => this.createUser(),
                confirmText: '创建',
                cancelText: '取消'
            });
            
            modal.show();
        } catch (error) {
            console.error('创建模态框错误:', error);
            alert('创建模态框失败: ' + error.message);
        }
    },

    // 显示编辑模态框
    showEditModal(userId) {
        const user = this.state.users.find(u => u.id === userId);
        if (!user) return;
        
        const modal = Modal.create({
            title: '编辑用户',
            body: `
                <div class="form-group">
                    <label>姓名</label>
                    <input type="text" id="edit-user-name" value="${user.name || ''}" placeholder="请输入姓名">
                </div>
                <div class="form-group">
                    <label>邮箱</label>
                    <input type="email" id="edit-user-email" value="${user.email || ''}" placeholder="请输入邮箱">
                </div>
                <div class="form-group">
                    <label>新密码（留空则不修改）</label>
                    <input type="password" id="edit-user-password" placeholder="请输入新密码">
                </div>
            `,
            onConfirm: () => this.updateUser(userId),
            confirmText: '保存',
            cancelText: '取消'
        });
        
        modal.show();
    },

    // 显示角色管理模态框
    showRoleModal(userId) {
        const user = this.state.users.find(u => u.id === userId);
        if (!user) return;
        
        // 加载用户角色和所有角色
        Promise.all([
            GraphQL.getUserRoles(userId),
            GraphQL.getRoles(1, 100, '')
        ]).then(([userRoles, rolesData]) => {
            const allRoles = rolesData.roles?.edges?.map(edge => edge.node) || [];
            
            const modal = Modal.create({
                title: '管理用户角色',
                body: `
                    <div class="form-group">
                        <label>用户：${user.name} (${user.email})</label>
                    </div>
                    <div class="form-group">
                        <label>当前角色</label>
                        <div id="current-roles" style="margin-top: 8px;">
                            ${userRoles.map(role => `
                                <span class="badge" style="margin: 2px; display: inline-block;">
                                    ${role}
                                    <button onclick="Users.removeRole('${userId}', '${role}')" style="background: none; border: none; color: #666; margin-left: 4px; cursor: pointer;">
                                        ×
                                    </button>
                                </span>
                            `).join('') || '<span style="opacity: 0.5;">暂无角色</span>'}
                        </div>
                    </div>
                    <div class="form-group">
                        <label>添加角色</label>
                        <select id="add-role-select" style="width: 100%; padding: 8px; border-radius: 4px; border: 1px solid #ddd;">
                            <option value="">选择角色...</option>
                            ${allRoles.map(role => `
                                <option value="${role.name}">${role.name}${role.description ? ` - ${role.description}` : ''}</option>
                            `).join('')}
                        </select>
                        <button onclick="Users.addRole('${userId}')" style="margin-top: 8px; padding: 8px 16px; background: #4f46e5; color: white; border: none; border-radius: 4px; cursor: pointer;">
                            添加角色
                        </button>
                    </div>
                `,
                onConfirm: () => modal.hide(),
                confirmText: '关闭',
                cancelText: '取消',
                showCancel: false
            });
            
            modal.show();
        }).catch(error => {
            console.error('加载角色数据错误:', error);
            alert('加载角色数据失败');
        });
    },

    // 创建用户
    async createUser() {
        const name = document.getElementById('user-name').value.trim();
        const email = document.getElementById('user-email').value.trim();
        const password = document.getElementById('user-password').value;
        const passwordConfirm = document.getElementById('user-password-confirm').value;
        
        // 验证输入
        if (!name || !email || !password) {
            alert('请填写所有必填字段');
            return;
        }
        
        if (password !== passwordConfirm) {
            alert('两次输入的密码不一致');
            return;
        }
        
        try {
            await GraphQL.createUser({
                name,
                email,
                password
            });
            
            alert('用户创建成功');
            Modal.current?.hide();
            this.loadUsers();
            
        } catch (error) {
            console.error('创建用户错误:', error);
            alert(`创建用户失败: ${error.message}`);
        }
    },

    // 更新用户
    async updateUser(userId) {
        const name = document.getElementById('edit-user-name').value.trim();
        const email = document.getElementById('edit-user-email').value.trim();
        const password = document.getElementById('edit-user-password').value;
        
        // 验证输入
        if (!name || !email) {
            alert('请填写姓名和邮箱');
            return;
        }
        
        const input = { name, email };
        if (password) {
            input.password = password;
        }
        
        try {
            await GraphQL.updateUser(userId, input);
            
            alert('用户更新成功');
            Modal.current?.hide();
            this.loadUsers();
            
        } catch (error) {
            console.error('更新用户错误:', error);
            alert(`更新用户失败: ${error.message}`);
        }
    },

    // 删除用户
    async deleteUser(userId) {
        if (!confirm('确定要删除这个用户吗？此操作不可撤销。')) {
            return;
        }
        
        try {
            await GraphQL.deleteUser(userId);
            
            alert('用户删除成功');
            this.loadUsers();
            
        } catch (error) {
            console.error('删除用户错误:', error);
            alert(`删除用户失败: ${error.message}`);
        }
    },

    // 添加角色
    async addRole(userId) {
        const select = document.getElementById('add-role-select');
        const role = select.value;
        
        if (!role) {
            alert('请选择角色');
            return;
        }
        
        try {
            await GraphQL.addUserRole(userId, role);
            
            alert('角色添加成功');
            this.showRoleModal(userId); // 重新加载模态框
            
        } catch (error) {
            console.error('添加角色错误:', error);
            alert(`添加角色失败: ${error.message}`);
        }
    },

    // 移除角色
    async removeRole(userId, role) {
        if (!confirm(`确定要移除角色 "${role}" 吗？`)) {
            return;
        }
        
        try {
            await GraphQL.deleteUserRole(userId, role);
            
            alert('角色移除成功');
            this.showRoleModal(userId); // 重新加载模态框
            
        } catch (error) {
            console.error('移除角色错误:', error);
            alert(`移除角色失败: ${error.message}`);
        }
    },

    // 显示加载
    showLoading() {
        const tbody = document.getElementById('users-table-body');
        if (tbody.children.length === 0 || tbody.children[0].querySelector('td[colspan]')) {
            tbody.innerHTML = `
                <tr>
                    <td colspan="6" style="text-align: center; padding: 40px;">
                        <div class="loading-spinner" style="width: 24px; height: 24px; margin: 0 auto;"></div>
                        <p style="margin-top: 8px; color: #666;">加载中...</p>
                    </td>
                </tr>
            `;
        }
    },

    // 隐藏加载
    hideLoading() {
        // 加载状态会在渲染时被替换
    },

    // 显示错误
    showError(message) {
        const tbody = document.getElementById('users-table-body');
        tbody.innerHTML = `
            <tr>
                <td colspan="6" style="text-align: center; padding: 40px; color: #ef4444;">
                    <i class="fas fa-exclamation-triangle"></i> ${message}
                </td>
            </tr>
        `;
    }
};

// 初始化用户管理模块
document.addEventListener('DOMContentLoaded', () => {
    Users.init();
});
