// 仪表板模块
const Dashboard = {
    // 初始化
    init() {
        this.bindEvents();
        
        // 检查当前页面是否是仪表板，如果是则加载数据
        const dashboardPage = document.getElementById('dashboard-page');
        if (dashboardPage && dashboardPage.classList.contains('active')) {
            this.loadData();
        }
    },

    // 绑定事件
    bindEvents() {
        // 防止重复绑定事件
        if (this.eventsBound) {
            return;
        }
        
        // 页面切换时重新加载数据 - 使用一次性事件监听器
        const pageChangedHandler = (e) => {
            if (e.detail.page === 'dashboard') {
                this.loadData();
            }
        };
        
        // 移除之前的事件监听器（如果存在）
        if (this.pageChangedHandler) {
            document.removeEventListener('pageChanged', this.pageChangedHandler);
        }
        
        // 保存事件处理器引用以便后续移除
        this.pageChangedHandler = pageChangedHandler;
        document.addEventListener('pageChanged', pageChangedHandler);
        
        // 刷新按钮点击事件
        const refreshBtn = document.getElementById('refresh-dashboard-btn');
        if (refreshBtn) {
            refreshBtn.addEventListener('click', () => {
                this.refreshData();
            });
        }
        
        this.eventsBound = true;
    },
    
    // 刷新数据
    refreshData() {
        this.loadData();
    },

    // 加载数据
    async loadData() {
        // 防止重复加载
        if (this.loading) {
            return;
        }
        
        this.loading = true;
        
        try {
            // 显示加载状态
            this.showLoading();
            
            const stats = await GraphQL.getStats();
            
            // 更新UI
            this.updateStats(stats);
            this.updateActivityLog();
            
        } catch (error) {
            this.showError('加载数据失败: ' + error.message);
        } finally {
            this.hideLoading();
            this.loading = false;
        }
    },

    // 更新统计数据
    updateStats(stats) {
        document.getElementById('users-count').textContent = stats.users;
        document.getElementById('roles-count').textContent = stats.roles;
        document.getElementById('companies-count').textContent = stats.companies;
        document.getElementById('policies-count').textContent = stats.policies;
    },

    // 更新活动日志
    updateActivityLog() {
        const activityList = document.getElementById('activity-list');
        
        // 清空现有活动
        activityList.innerHTML = '';
        
        // 添加示例活动（实际应该从API获取）
        const activities = [
            {
                icon: 'fa-user-plus',
                text: '新用户注册',
                time: '5分钟前'
            },
            {
                icon: 'fa-role',
                text: '角色权限已更新',
                time: '1小时前'
            },
            {
                icon: 'fa-building',
                text: '新公司已添加',
                time: '2小时前'
            },
            {
                icon: 'fa-key',
                text: '权限策略已重新加载',
                time: '3小时前'
            }
        ];
        
        activities.forEach(activity => {
            const activityItem = document.createElement('div');
            activityItem.className = 'activity-item';
            activityItem.innerHTML = `
                <i class="fas ${activity.icon}"></i>
                <p>${activity.text}</p>
                <span class="activity-time">${activity.time}</span>
            `;
            activityList.appendChild(activityItem);
        });
    },

    // 显示加载
    showLoading() {
        // 可以在这里添加加载指示器
        const stats = document.querySelectorAll('.stat-info h3');
        stats.forEach(stat => {
            if (stat.textContent === '0') {
                stat.innerHTML = '<span class="loading-dots">...</span>';
            }
        });
    },

    // 隐藏加载
    hideLoading() {
        // 移除加载指示器
        const loadingDots = document.querySelectorAll('.loading-dots');
        loadingDots.forEach(dot => dot.remove());
    },

    // 显示错误
    showError(message) {
        // 在实际应用中，这里可以显示错误提示
        console.error('仪表板错误:', message);
    }
};

// 初始化仪表板模块
document.addEventListener('DOMContentLoaded', () => {
    Dashboard.init();
});
