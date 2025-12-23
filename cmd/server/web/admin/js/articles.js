// 文章管理模块
const Articles = {
    // 状态
    state: {
        currentPage: 1,
        pageSize: 10,
        search: '',
        status: '',
        category: '',
        total: 0,
        articles: []
    },

    // 初始化
    init() {
        if (this.initialized) return;
        
        this.bindEvents();
        this.initialized = true;
    },

    // 绑定事件
    bindEvents() {
        // 防止重复绑定事件
        if (this.eventsBound) {
            return;
        }
        
        console.log('开始绑定文章管理事件...');
        
        // 添加文章按钮
        const addArticleBtn = document.getElementById('add-article-btn');
        if (addArticleBtn) {
            console.log('找到添加文章按钮，绑定点击事件');
            addArticleBtn.addEventListener('click', () => {
                console.log('添加文章按钮被点击');
                this.showAddModal();
            });
        } else {
            console.warn('未找到添加文章按钮，元素可能尚未加载');
            // 延迟重试
            setTimeout(() => {
                console.log('重试绑定添加文章按钮');
                this.bindEvents();
            }, 100);
            return;
        }
        
        // 搜索输入
        const articleSearch = document.getElementById('article-search');
        if (articleSearch) {
            articleSearch.addEventListener('input', (e) => {
                this.state.search = e.target.value;
                this.debouncedSearch();
            });
        }
        
        // 状态筛选
        const statusFilter = document.getElementById('article-status-filter');
        if (statusFilter) {
            statusFilter.addEventListener('change', (e) => {
                this.state.status = e.target.value;
                this.state.currentPage = 1;
                this.loadArticles();
            });
        }
        
        // 分类筛选
        const categoryFilter = document.getElementById('article-category-filter');
        if (categoryFilter) {
            categoryFilter.addEventListener('change', (e) => {
                this.state.category = e.target.value;
                this.state.currentPage = 1;
                this.loadArticles();
            });
        }
        
        // 分页按钮
        const articlesPrev = document.getElementById('articles-prev');
        if (articlesPrev) {
            articlesPrev.addEventListener('click', () => this.prevPage());
        }
        
        const articlesNext = document.getElementById('articles-next');
        if (articlesNext) {
            articlesNext.addEventListener('click', () => this.nextPage());
        }
        
        // 分页大小
        const articlesPageSize = document.getElementById('articles-page-size');
        if (articlesPageSize) {
            articlesPageSize.addEventListener('change', (e) => {
                this.state.pageSize = parseInt(e.target.value);
                this.state.currentPage = 1;
                this.loadArticles();
            });
        }
        
        // 页面切换时加载文章
        const pageChangedHandler = (e) => {
            if (e.detail.page === 'articles') {
                console.log('切换到文章管理页面，加载文章');
                this.loadArticles();
            }
        };
        
        // 移除之前的事件监听器（如果存在）
        if (this.pageChangedHandler) {
            document.removeEventListener('pageChanged', this.pageChangedHandler);
        }
        
        // 保存事件处理器引用以便后续移除
        this.pageChangedHandler = pageChangedHandler;
        document.addEventListener('pageChanged', pageChangedHandler);
        
        console.log('文章管理事件绑定完成');
        this.eventsBound = true;
    },

    // 防抖搜索
    debouncedSearch: null,

    // 加载文章
    async loadArticles() {
        // 防止重复加载
        if (this.loading) {
            return;
        }
        
        this.loading = true;
        
        try {
            this.showLoading();
            
            // 构建查询条件
            const where = {};
            if (this.state.search) {
                where.or = [
                    { titleContains: this.state.search },
                    { contentContains: this.state.search }
                ];
            }
            if (this.state.status) {
                where.status = this.state.status;
            }
            if (this.state.category) {
                where.category = this.state.category;
            }
            
            const data = await GraphQL.getArticles(
                this.state.currentPage,
                this.state.pageSize,
                where
            );
            
            this.state.articles = data.articles?.edges?.map(edge => edge.node) || [];
            this.state.total = data.articles?.totalCount || 0;
            
            await this.renderArticles();
            this.updatePagination();
            
        } catch (error) {
            this.showError('加载文章失败');
        } finally {
            this.loading = false;
            this.hideLoading();
        }
    },

    // 渲染文章表格
    async renderArticles() {
        const tbody = document.getElementById('articles-table-body');
        tbody.innerHTML = '';
        
        if (this.state.articles.length === 0) {
            tbody.innerHTML = `
                <tr>
                    <td colspan="8" style="text-align: center; padding: 40px;">
                        ${this.state.search || this.state.status || this.state.category ? '未找到匹配的文章' : '暂无文章数据'}
                    </td>
                </tr>
            `;
            return;
        }
        
        // 渲染每一行
        this.state.articles.forEach(article => {
            const tr = document.createElement('tr');
            
            // 状态标签
            let statusBadge = '';
            switch(article.status) {
                case 'draft':
                    statusBadge = '<span class="badge" style="background: #f59e0b; color: white;">草稿</span>';
                    break;
                case 'published':
                    statusBadge = '<span class="badge" style="background: #10b981; color: white;">已发布</span>';
                    break;
                case 'deleted':
                    statusBadge = '<span class="badge" style="background: #ef4444; color: white;">已删除</span>';
                    break;
            }
            
            tr.innerHTML = `
                <td>${article.id}</td>
                <td>
                    <div style="font-weight: 500; margin-bottom: 4px;">${article.title}</div>
                    ${article.summary ? `<div style="font-size: 12px; color: #666; max-width: 300px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">${article.summary}</div>` : ''}
                </td>
                <td>${article.category || '-'}</td>
                <td>${statusBadge}</td>
                <td>${article.author?.name || '未知作者'}</td>
                <td>${article.publishedAt ? new Date(article.publishedAt).toLocaleDateString() : '-'}</td>
                <td>${new Date(article.createdAt).toLocaleDateString()}</td>
                <td>
                    <div class="table-actions">
                        <button class="action-btn edit" data-action="edit" data-article-id="${article.id}">
                            <i class="fas fa-edit"></i> 编辑
                        </button>
                        ${article.status === 'draft' ? `
                            <button class="action-btn" data-action="publish" data-article-id="${article.id}" style="background: #10b981; color: white;">
                                <i class="fas fa-paper-plane"></i> 发布
                            </button>
                        ` : ''}
                        ${article.status === 'published' ? `
                            <button class="action-btn" data-action="unpublish" data-article-id="${article.id}" style="background: #f59e0b; color: white;">
                                <i class="fas fa-undo"></i> 取消发布
                            </button>
                        ` : ''}
                        <button class="action-btn delete" data-action="delete" data-article-id="${article.id}">
                            <i class="fas fa-trash"></i> 删除
                        </button>
                    </div>
                </td>
            `;
            
            // 绑定按钮事件
            const editBtn = tr.querySelector('.action-btn.edit');
            const publishBtn = tr.querySelector('.action-btn[data-action="publish"]');
            const unpublishBtn = tr.querySelector('.action-btn[data-action="unpublish"]');
            const deleteBtn = tr.querySelector('.action-btn.delete');
            
            if (editBtn) {
                editBtn.addEventListener('click', (e) => {
                    e.preventDefault();
                    this.showEditModal(article.id);
                });
            }
            
            if (publishBtn) {
                publishBtn.addEventListener('click', (e) => {
                    e.preventDefault();
                    this.publishArticle(article.id);
                });
            }
            
            if (unpublishBtn) {
                unpublishBtn.addEventListener('click', (e) => {
                    e.preventDefault();
                    this.unpublishArticle(article.id);
                });
            }
            
            if (deleteBtn) {
                deleteBtn.addEventListener('click', (e) => {
                    e.preventDefault();
                    this.deleteArticle(article.id);
                });
            }
            
            tbody.appendChild(tr);
        });
    },

    // 更新分页信息
    updatePagination() {
        const totalPages = Math.ceil(this.state.total / this.state.pageSize) || 1;
        
        document.getElementById('articles-page-info').textContent = 
            `第${this.state.currentPage}页，共${totalPages}页`;
        
        document.getElementById('articles-prev').disabled = this.state.currentPage <= 1;
        document.getElementById('articles-next').disabled = this.state.currentPage >= totalPages;
    },

    // 上一页
    prevPage() {
        if (this.state.currentPage > 1) {
            this.state.currentPage--;
            this.loadArticles();
        }
    },

    // 下一页
    nextPage() {
        const totalPages = Math.ceil(this.state.total / this.state.pageSize) || 1;
        if (this.state.currentPage < totalPages) {
            this.state.currentPage++;
            this.loadArticles();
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
                title: '发布文章',
                body: `
                    <div class="form-group">
                        <label>标题</label>
                        <input type="text" id="article-title" placeholder="请输入文章标题">
                    </div>
                    <div class="form-group">
                        <label>分类</label>
                        <input type="text" id="article-category" placeholder="请输入文章分类（可选）">
                    </div>
                    <div class="form-group">
                        <label>标签（用逗号分隔）</label>
                        <input type="text" id="article-tags" placeholder="标签1,标签2,标签3（可选）">
                    </div>
                    <div class="form-group">
                        <label>摘要</label>
                        <textarea id="article-summary" placeholder="请输入文章摘要（可选）" rows="3"></textarea>
                    </div>
                    <div class="form-group">
                        <label>封面图URL</label>
                        <input type="text" id="article-cover-image" placeholder="请输入封面图URL（可选）">
                    </div>
                    <div class="form-group">
                        <label>内容</label>
                        <textarea id="article-content" placeholder="请输入文章内容" rows="10"></textarea>
                    </div>
                    <div class="form-group">
                        <label>状态</label>
                        <select id="article-status">
                            <option value="draft">草稿</option>
                            <option value="published">立即发布</option>
                        </select>
                    </div>
                `,
                onConfirm: () => this.createArticle(),
                confirmText: '发布',
                cancelText: '取消'
            });
            
            modal.show();
        } catch (error) {
            console.error('创建模态框错误:', error);
            alert('创建模态框失败: ' + error.message);
        }
    },

    // 显示编辑模态框
    showEditModal(articleId) {
        const article = this.state.articles.find(a => a.id === articleId);
        if (!article) return;
        
        const modal = Modal.create({
            title: '编辑文章',
            body: `
                <div class="form-group">
                    <label>标题</label>
                    <input type="text" id="edit-article-title" value="${article.title || ''}" placeholder="请输入文章标题">
                </div>
                <div class="form-group">
                    <label>分类</label>
                    <input type="text" id="edit-article-category" value="${article.category || ''}" placeholder="请输入文章分类（可选）">
                </div>
                <div class="form-group">
                    <label>标签（用逗号分隔）</label>
                    <input type="text" id="edit-article-tags" value="${article.tags?.join(', ') || ''}" placeholder="标签1,标签2,标签3（可选）">
                </div>
                <div class="form-group">
                    <label>摘要</label>
                    <textarea id="edit-article-summary" placeholder="请输入文章摘要（可选）" rows="3">${article.summary || ''}</textarea>
                </div>
                <div class="form-group">
                    <label>封面图URL</label>
                    <input type="text" id="edit-article-cover-image" value="${article.coverImage || ''}" placeholder="请输入封面图URL（可选）">
                </div>
                <div class="form-group">
                    <label>内容</label>
                    <textarea id="edit-article-content" placeholder="请输入文章内容" rows="10">${article.content || ''}</textarea>
                </div>
                <div class="form-group">
                    <label>状态</label>
                    <select id="edit-article-status">
                        <option value="draft" ${article.status === 'draft' ? 'selected' : ''}>草稿</option>
                        <option value="published" ${article.status === 'published' ? 'selected' : ''}>已发布</option>
                    </select>
                </div>
            `,
            onConfirm: () => this.updateArticle(articleId),
            confirmText: '保存',
            cancelText: '取消'
        });
        
        modal.show();
    },

    // 创建文章
    async createArticle() {
        const title = document.getElementById('article-title').value.trim();
        const category = document.getElementById('article-category').value.trim();
        const tagsInput = document.getElementById('article-tags').value.trim();
        const summary = document.getElementById('article-summary').value.trim();
        const coverImage = document.getElementById('article-cover-image').value.trim();
        const content = document.getElementById('article-content').value.trim();
        const status = document.getElementById('article-status').value;
        
        // 验证输入
        if (!title) {
            alert('文章标题不能为空');
            return;
        }
        if (!content) {
            alert('文章内容不能为空');
            return;
        }
        
        // 处理标签
        const tags = tagsInput ? tagsInput.split(',').map(tag => tag.trim()).filter(tag => tag) : [];
        
        // 获取当前用户ID
        const currentUser = Auth.getCurrentUser();
        if (!currentUser || !currentUser.id) {
            alert('无法获取用户信息，请重新登录');
            return;
        }
        
        const input = {
            title,
            content,
            authorID: currentUser.id,
            status
        };
        
        if (category) input.category = category;
        if (tags.length > 0) input.tags = tags;
        if (summary) input.summary = summary;
        if (coverImage) input.coverImage = coverImage;
        if (status === 'published') {
            input.publishedAt = new Date().toISOString();
        }
        
        try {
            await GraphQL.createArticle(input);
            
            alert('文章创建成功');
            Modal.current?.hide();
            this.loadArticles();
            
        } catch (error) {
            console.error('创建文章错误:', error);
            alert(`创建文章失败: ${error.message}`);
        }
    },

    // 更新文章
    async updateArticle(articleId) {
        const title = document.getElementById('edit-article-title').value.trim();
        const category = document.getElementById('edit-article-category').value.trim();
        const tagsInput = document.getElementById('edit-article-tags').value.trim();
        const summary = document.getElementById('edit-article-summary').value.trim();
        const coverImage = document.getElementById('edit-article-cover-image').value.trim();
        const content = document.getElementById('edit-article-content').value.trim();
        const status = document.getElementById('edit-article-status').value;
        
        // 验证输入
        if (!title) {
            alert('文章标题不能为空');
            return;
        }
        if (!content) {
            alert('文章内容不能为空');
            return;
        }
        
        // 处理标签
        const tags = tagsInput ? tagsInput.split(',').map(tag => tag.trim()).filter(tag => tag) : [];
        
        const input = {
            title,
            content,
            status
        };
        
        if (category) input.category = category;
        if (tags.length > 0) input.tags = tags;
        if (summary) input.summary = summary;
        if (coverImage) input.coverImage = coverImage;
        
        try {
            await GraphQL.updateArticle(articleId, input);
            
            alert('文章更新成功');
            Modal.current?.hide();
            this.loadArticles();
            
        } catch (error) {
            console.error('更新文章错误:', error);
            alert(`更新文章失败: ${error.message}`);
        }
    },

    // 发布文章
    async publishArticle(articleId) {
        if (!confirm('确定要发布这篇文章吗？')) {
            return;
        }
        
        try {
            await GraphQL.publishArticle(articleId);
            alert('文章发布成功');
            this.loadArticles();
        } catch (error) {
            console.error('发布文章错误:', error);
            alert(`发布文章失败: ${error.message}`);
        }
    },

    // 取消发布文章
    async unpublishArticle(articleId) {
        if (!confirm('确定要取消发布这篇文章吗？')) {
            return;
        }
        
        try {
            await GraphQL.unpublishArticle(articleId);
            alert('文章已取消发布');
            this.loadArticles();
        } catch (error) {
            console.error('取消发布文章错误:', error);
            alert(`取消发布文章失败: ${error.message}`);
        }
    },

    // 删除文章
    async deleteArticle(articleId) {
        if (!confirm('确定要删除这篇文章吗？删除后文章将进入回收站。')) {
            return;
        }
        
        try {
            await GraphQL.deleteArticle(articleId);
            alert('文章删除成功');
            this.loadArticles();
        } catch (error) {
            console.error('删除文章错误:', error);
            alert(`删除文章失败: ${error.message}`);
        }
    },

    // 显示加载
    showLoading() {
        if (typeof App !== 'undefined' && typeof App.showLoading === 'function') {
            App.showLoading();
        }
    },

    // 隐藏加载
    hideLoading() {
        if (typeof App !== 'undefined' && typeof App.hideLoading === 'function') {
            App.hideLoading();
        }
    },

    // 显示错误
    showError(message) {
        if (typeof Utils !== 'undefined' && typeof Utils.showNotification === 'function') {
            Utils.showNotification(message, 'error');
        } else {
            alert(message);
        }
    }
};

// 初始化防抖搜索函数
if (typeof Utils !== 'undefined' && typeof Utils.debounce === 'function') {
    Articles.debouncedSearch = Utils.debounce(function() {
        Articles.state.currentPage = 1;
        Articles.loadArticles();
    }, 300);
} else {
    // 如果Utils未定义，使用简单的防抖实现
    Articles.debouncedSearch = function() {
        Articles.state.currentPage = 1;
        Articles.loadArticles();
    };
}

// 全局初始化函数
function initArticles() {
    // 等待DOM完全加载
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => {
            Articles.init();
        });
    } else {
        Articles.init();
    }
}

// 自动初始化
initArticles();
