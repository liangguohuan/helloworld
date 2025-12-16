// 公司管理模块
const Companies = {
    // 状态
    state: {
        currentPage: 1,
        pageSize: 10,
        search: '',
        total: 0,
        companies: []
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
                this.loadCompanies();
            }.bind(this), 300);
        } else {
            // 如果Utils未定义，使用简单的防抖实现
            this.debouncedSearch = this.debounce(function() {
                this.state.currentPage = 1;
                this.loadCompanies();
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
        
        // 添加公司按钮
        const addCompanyBtn = document.getElementById('add-company-btn');
        if (addCompanyBtn) {
            addCompanyBtn.addEventListener('click', () => {
                this.showAddModal();
            });
        }
        
        // 搜索输入
        const companySearch = document.getElementById('company-search');
        if (companySearch) {
            companySearch.addEventListener('input', (e) => {
                this.state.search = e.target.value;
                this.debouncedSearch();
            });
        }
        
        // 分页按钮
        const companiesPrev = document.getElementById('companies-prev');
        if (companiesPrev) {
            companiesPrev.addEventListener('click', () => this.prevPage());
        }
        
        const companiesNext = document.getElementById('companies-next');
        if (companiesNext) {
            companiesNext.addEventListener('click', () => this.nextPage());
        }
        
        // 分页大小
        const companiesPageSize = document.getElementById('companies-page-size');
        if (companiesPageSize) {
            companiesPageSize.addEventListener('change', (e) => {
                this.state.pageSize = parseInt(e.target.value);
                this.state.currentPage = 1;
                this.loadCompanies();
            });
        }
        
        // 页面切换时加载公司 - 使用一次性事件监听器
        const pageChangedHandler = (e) => {
            if (e.detail.page === 'companies') {
                this.loadCompanies();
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
        this.loadCompanies();
    }, 300),

    // 加载公司
    async loadCompanies() {
        // 防止重复加载
        if (this.loading) {
            return;
        }
        
        this.loading = true;
        
        try {
            this.showLoading();
            
            const data = await GraphQL.getCompanies(
                this.state.currentPage,
                this.state.pageSize,
                this.state.search
            );
            
            this.state.companies = data.companies?.edges?.map(edge => edge.node) || [];
            this.state.total = data.companies?.totalCount || 0;
            
            this.renderCompanies();
            this.updatePagination();
            
        } catch (error) {
            this.showError('加载公司失败');
        } finally {
            this.hideLoading();
            this.loading = false;
        }
    },

    // 渲染公司表格
    renderCompanies() {
        const tbody = document.getElementById('companies-table-body');
        tbody.innerHTML = '';
        
        if (this.state.companies.length === 0) {
            tbody.innerHTML = `
                <tr>
                    <td colspan="5" style="text-align: center; padding: 40px;">
                        ${this.state.search ? '未找到匹配的公司' : '暂无公司数据'}
                    </td>
                </tr>
            `;
            return;
        }
        
        this.state.companies.forEach(company => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${company.id}</td>
                <td>${company.name}</td>
                <td>${new Date(company.createdAt).toLocaleDateString()}</td>
                <td>${new Date(company.updatedAt).toLocaleDateString()}</td>
                <td>
                    <div class="table-actions">
                        <button class="action-btn edit" onclick="Companies.showEditModal('${company.id}')">
                            <i class="fas fa-edit"></i> 编辑
                        </button>
                        <button class="action-btn delete" onclick="Companies.deleteCompany('${company.id}')">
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
        
        document.getElementById('companies-page-info').textContent = 
            `第${this.state.currentPage}页，共${totalPages}页`;
        
        document.getElementById('companies-prev').disabled = this.state.currentPage <= 1;
        document.getElementById('companies-next').disabled = this.state.currentPage >= totalPages;
    },

    // 上一页
    prevPage() {
        if (this.state.currentPage > 1) {
            this.state.currentPage--;
            this.loadCompanies();
        }
    },

    // 下一页
    nextPage() {
        const totalPages = Math.ceil(this.state.total / this.state.pageSize) || 1;
        if (this.state.currentPage < totalPages) {
            this.state.currentPage++;
            this.loadCompanies();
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
                title: '添加公司',
                body: `
                    <div class="form-group">
                        <label>公司名称</label>
                        <input type="text" id="company-name" placeholder="请输入公司名称">
                    </div>
                `,
                onConfirm: () => this.createCompany(),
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
    showEditModal(companyId) {
        const company = this.state.companies.find(c => c.id === companyId);
        if (!company) return;
        
        const modal = Modal.create({
            title: '编辑公司',
            body: `
                <div class="form-group">
                    <label>公司名称</label>
                    <input type="text" id="edit-company-name" value="${company.name}" placeholder="请输入公司名称">
                </div>
            `,
            onConfirm: () => this.updateCompany(companyId),
            confirmText: '保存',
            cancelText: '取消'
        });
        
        modal.show();
    },

    // 创建公司
    async createCompany() {
        const name = document.getElementById('company-name').value.trim();
        
        // 验证输入
        if (!name) {
            alert('请输入公司名称');
            return;
        }
        
        try {
            await GraphQL.createCompany({
                name
            });
            
            alert('公司创建成功');
            Modal.current?.hide();
            this.loadCompanies();
            
        } catch (error) {
            console.error('创建公司错误:', error);
            alert(`创建公司失败: ${error.message}`);
        }
    },

    // 更新公司
    async updateCompany(companyId) {
        const name = document.getElementById('edit-company-name').value.trim();
        
        // 验证输入
        if (!name) {
            alert('请输入公司名称');
            return;
        }
        
        try {
            await GraphQL.updateCompany(companyId, {
                name
            });
            
            alert('公司更新成功');
            Modal.current?.hide();
            this.loadCompanies();
            
        } catch (error) {
            console.error('更新公司错误:', error);
            alert(`更新公司失败: ${error.message}`);
        }
    },

    // 删除公司
    async deleteCompany(companyId) {
        const company = this.state.companies.find(c => c.id === companyId);
        if (!company) return;
        
        if (!confirm(`确定要删除公司 "${company.name}" 吗？此操作不可撤销。`)) {
            return;
        }
        
        try {
            await GraphQL.deleteCompany(companyId);
            
            alert('公司删除成功');
            this.loadCompanies();
            
        } catch (error) {
            console.error('删除公司错误:', error);
            alert(`删除公司失败: ${error.message}`);
        }
    },

    // 显示加载
    showLoading() {
        const tbody = document.getElementById('companies-table-body');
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
        const tbody = document.getElementById('companies-table-body');
        tbody.innerHTML = `
            <tr>
                <td colspan="5" style="text-align: center; padding: 40px; color: #ef4444;">
                    <i class="fas fa-exclamation-triangle"></i> ${message}
                </td>
            </tr>
        `;
    }
};

// 初始化公司管理模块
document.addEventListener('DOMContentLoaded', () => {
    Companies.init();
});
