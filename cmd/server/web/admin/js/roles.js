// 角色管理模块
const Roles = {
    // 状态
    state: {
        currentPage: 1,
        pageSize: 10,
        search: '',
        total: 0,
        roles: []
    },

    // 初始化
    init() {
        if (this.initialized) {
            return;
        }
        
        // 初始化防抖搜索函数
        if (typeof Utils !== 'undefined' && typeof Utils.debounce === 'function') {
            this.debouncedSearch = Utils.debounce(function() {
                this.state.currentPage = 1;
                this.loadRoles();
            }.bind(this), 300);
        } else {
            // 如果Utils未定义，使用简单的防抖实现
            this.debouncedSearch = this.debounce(function() {
                this.state.currentPage = 1;
                this.loadRoles();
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
        
        // 添加角色按钮
        const addRoleBtn = document.getElementById('add-role-btn');
        if (addRoleBtn) {
            addRoleBtn.addEventListener('click', () => {
                this.showAddModal();
            });
        }
        
        // 搜索输入
        const roleSearch = document.getElementById('role-search');
        if (roleSearch) {
            roleSearch.addEventListener('input', (e) => {
                this.state.search = e.target.value;
                this.debouncedSearch();
            });
        }
        
        // 分页按钮
        const rolesPrev = document.getElementById('roles-prev');
        if (rolesPrev) {
            rolesPrev.addEventListener('click', () => this.prevPage());
        }
        
        const rolesNext = document.getElementById('roles-next');
        if (rolesNext) {
            rolesNext.addEventListener('click', () => this.nextPage());
        }
        
        // 分页大小
        const rolesPageSize = document.getElementById('roles-page-size');
        if (rolesPageSize) {
            rolesPageSize.addEventListener('change', (e) => {
                this.state.pageSize = parseInt(e.target.value);
                this.state.currentPage = 1;
                this.loadRoles();
            });
        }
        
        // 页面切换时加载角色 - 使用一次性事件监听器
        const pageChangedHandler = (e) => {
            if (e.detail.page === 'roles') {
                this.loadRoles();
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
    debouncedSearch: Utils.debounce(function() {
        this.state.currentPage = 1;
        this.loadRoles();
    }, 300),

    // 加载角色
    async loadRoles() {
        // 防止重复加载
        if (this.loading) {
            return;
        }
        
        this.loading = true;
        
        try {
            this.showLoading();
            
            const data = await GraphQL.getRoles(
                this.state.currentPage,
                this.state.pageSize,
                this.state.search
            );
            
            this.state.roles = data.roles?.edges?.map(edge => edge.node) || [];
            this.state.total = data.roles?.totalCount || 0;
            
            this.renderRoles();
            this.updatePagination();
            
        } catch (error) {
            this.showError('加载角色失败: ' + error.message);
        } finally {
            this.hideLoading();
            this.loading = false;
        }
    },

    // 渲染角色表格
    renderRoles() {
        const tbody = document.getElementById('roles-table-body');
        tbody.innerHTML = '';
        
        if (this.state.roles.length === 0) {
            tbody.innerHTML = `
                <tr>
                    <td colspan="5" style="text-align: center; padding: 40px;">
                        ${this.state.search ? '未找到匹配的角色' : '暂无角色数据'}
                    </td>
                </tr>
            `;
            return;
        }
        
        this.state.roles.forEach(role => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${role.id}</td>
                <td><span class="badge">${role.name}</span></td>
                <td>${role.description || 'N/A'}</td>
                <td>${new Date(role.createdAt).toLocaleDateString()}</td>
                <td>
                    <div class="table-actions">
                        <button class="action-btn edit" onclick="Roles.showEditModal('${role.id}')">
                            <i class="fas fa-edit"></i> 编辑
                        </button>
                        <button class="action-btn delete" onclick="Roles.deleteRole('${role.id}')">
                            <i class="fas fa-trash"></i> 删除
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
        
        const pageInfoEl = document.getElementById('roles-page-info');
        if (pageInfoEl) {
            pageInfoEl.textContent = `第${this.state.currentPage}页，共${totalPages}页`;
        } else {
            console.error('roles-page-info 元素未找到');
        }
        
        const prevBtn = document.getElementById('roles-prev');
        if (prevBtn) {
            prevBtn.disabled = this.state.currentPage <= 1;
        }
        
        const nextBtn = document.getElementById('roles-next');
        if (nextBtn) {
            nextBtn.disabled = this.state.currentPage >= totalPages;
        }
    },

    // 上一页
    prevPage() {
        if (this.state.currentPage > 1) {
            this.state.currentPage--;
            this.loadRoles();
        }
    },

    // 下一页
    nextPage() {
        const totalPages = Math.ceil(this.state.total / this.state.pageSize) || 1;
        if (this.state.currentPage < totalPages) {
            this.state.currentPage++;
            this.loadRoles();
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
                title: '添加角色',
                body: `
                    <div class="form-group">
                        <label>角色名称</label>
                        <input type="text" id="role-name" placeholder="请输入角色名称（如：admin、user）">
                    </div>
                    <div class="form-group">
                        <label>描述</label>
                        <textarea id="role-description" rows="3" placeholder="请输入角色描述"></textarea>
                    </div>
                `,
                onConfirm: () => this.createRole(),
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
    showEditModal(roleId) {
        const role = this.state.roles.find(r => r.id === roleId);
        if (!role) return;
        
        const modal = Modal.create({
            title: '编辑角色',
            body: `
                <div class="form-group">
                    <label>角色名称</label>
                    <input type="text" id="edit-role-name" value="${role.name}" placeholder="请输入角色名称">
                </div>
                <div class="form-group">
                    <label>描述</label>
                    <textarea id="edit-role-description" rows="3" placeholder="请输入角色描述">${role.description || ''}</textarea>
                </div>
            `,
            onConfirm: () => this.updateRole(roleId),
            confirmText: '保存',
            cancelText: '取消'
        });
        
        modal.show();
    },

    // 创建角色
    async createRole() {
        const name = document.getElementById('role-name').value.trim();
        const description = document.getElementById('role-description').value.trim();
        
        // 验证输入
        if (!name) {
            alert('请输入角色名称');
            return;
        }
        
        try {
            await GraphQL.createRole({
                name,
                description: description || undefined
            });
            
            alert('角色创建成功');
            Modal.current?.hide();
            this.loadRoles();
            
        } catch (error) {
            console.error('创建角色错误:', error);
            alert(`创建角色失败: ${error.message}`);
        }
    },

    // 更新角色
    async updateRole(roleId) {
        const name = document.getElementById('edit-role-name').value.trim();
        const description = document.getElementById('edit-role-description').value.trim();
        
        // 验证输入
        if (!name) {
            alert('请输入角色名称');
            return;
        }
        
        const input = { name };
        if (description !== undefined) {
            input.description = description || null;
        }
        
        try {
            await GraphQL.updateRole(roleId, input);
            
            alert('角色更新成功');
            Modal.current?.hide();
            this.loadRoles();
            
        } catch (error) {
            console.error('更新角色错误:', error);
            alert(`更新角色失败: ${error.message}`);
        }
    },

    // 删除角色
    async deleteRole(roleId) {
        const role = this.state.roles.find(r => r.id === roleId);
        if (!role) return;
        
        if (!confirm(`确定要删除角色 "${role.name}" 吗？此操作不可撤销，并且会删除所有相关的权限策略。`)) {
            return;
        }
        
        try {
            await GraphQL.deleteRole(roleId);
            
            alert('角色删除成功');
            this.loadRoles();
            
        } catch (error) {
            console.error('删除角色错误:', error);
            alert(`删除角色失败: ${error.message}`);
        }
    },

    // 显示加载
    showLoading() {
        const tbody = document.getElementById('roles-table-body');
        if (tbody.children.length === 0 || tbody.children[0].querySelector('td[colspan]')) {
            tbody.innerHTML = `
                <tr>
                    <td colspan="5" style="text-align: center; padding: 40px;">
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
        const tbody = document.getElementById('roles-table-body');
        tbody.innerHTML = `
            <tr>
                <td colspan="5" style="text-align: center; padding: 40px; color: #ef4444;">
                    <i class="fas fa-exclamation-triangle"></i> ${message}
                </td>
            </tr>
        `;
    }
};

// 初始化角色管理模块
document.addEventListener('DOMContentLoaded', () => {
    Roles.init();
});
