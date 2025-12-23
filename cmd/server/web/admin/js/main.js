// 工具模块
const Utils = {
    // 防抖函数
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

    // 格式化日期
    formatDate(date) {
        if (!date) return 'N/A';
        const d = new Date(date);
        return d.toLocaleDateString() + ' ' + d.toLocaleTimeString();
    },

    // 显示通知
    showNotification(message, type = 'success') {
        // 创建通知元素
        const notification = document.createElement('div');
        notification.className = `notification notification-${type}`;
        notification.innerHTML = `
            <div class="notification-content">
                <i class="fas ${type === 'success' ? 'fa-check-circle' : 'fa-exclamation-circle'}"></i>
                <span>${message}</span>
            </div>
            <button class="notification-close" onclick="this.parentElement.remove()">
                <i class="fas fa-times"></i>
            </button>
        `;
        
        // 添加到页面
        document.body.appendChild(notification);
        
        // 自动移除
        setTimeout(() => {
            if (notification.parentElement) {
                notification.remove();
            }
        }, 5000);
    },

    // 验证邮箱
    validateEmail(email) {
        const re = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
        return re.test(email);
    },

    // 验证密码强度
    validatePassword(password) {
        // 至少8个字符，包含字母和数字
        const re = /^(?=.*[A-Za-z])(?=.*\d)[A-Za-z\d@$!%*#?&]{8,}$/;
        return re.test(password);
    }
};

// 模态框模块
const Modal = {
    current: null,

    // 创建模态框
    create(options) {
        const modal = Object.create(this);
        Object.assign(modal, options);
        return modal;
    },

    // 显示模态框
    show() {
        // 移除现有的模态框
        if (Modal.current) {
            Modal.current.hide();
        }
        
        // 创建模态框元素
        const modalOverlay = document.createElement('div');
        modalOverlay.className = 'modal-overlay';
        
        const modal = document.createElement('div');
        modal.className = 'modal';
        
        modal.innerHTML = `
            <div class="modal-header">
                <h3>${this.title}</h3>
                <button class="modal-close" onclick="Modal.current.hide()">×</button>
            </div>
            <div class="modal-body">
                ${this.body}
            </div>
            <div class="modal-footer">
                ${this.showCancel !== false ? `
                    <button class="btn btn-secondary" onclick="Modal.current.hide()">${this.cancelText || '取消'}</button>
                ` : ''}
                <button class="btn btn-primary" onclick="Modal.current.confirm()">${this.confirmText || '确认'}</button>
            </div>
        `;
        
        modalOverlay.appendChild(modal);
        document.getElementById('modal-container').appendChild(modalOverlay);
        
        // 设置当前模态框
        Modal.current = this;
        this.element = modalOverlay;
        
        // 添加ESC键关闭功能
        this.escHandler = (e) => {
            if (e.key === 'Escape') {
                this.hide();
            }
        };
        document.addEventListener('keydown', this.escHandler);
    },

    // 隐藏模态框
    hide() {
        if (this.element && this.element.parentElement) {
            this.element.remove();
        }
        if (this.escHandler) {
            document.removeEventListener('keydown', this.escHandler);
        }
        Modal.current = null;
    },

    // 确认操作
    confirm() {
        if (typeof this.onConfirm === 'function') {
            this.onConfirm();
        }
        this.hide();
    }
};

// 主应用模块
const App = {
    // 初始化
    init() {
        this.bindEvents();
        this.setupNavigation();
        this.checkAuthState();
    },

    // 绑定事件
    bindEvents() {
        // 侧边栏切换
        document.getElementById('sidebar-toggle').addEventListener('click', () => this.toggleSidebar());
        
        // 用户菜单
        document.querySelector('.user-menu').addEventListener('click', () => this.toggleUserMenu());
        
        // Casbin链接点击事件
        const casbinBtn = document.getElementById('open-casbin-btn');
        if (casbinBtn) {
            casbinBtn.addEventListener('click', (e) => {
                e.preventDefault();
                this.openCasbinManager();
            });
        }
    },
    
    // 打开Casbin权限管理器
    openCasbinManager() {
        const token = localStorage.getItem('jwt_token');
        if (!token) {
            Utils.showNotification('请先登录', 'error');
            return;
        }
        
        // 构建带有token的Casbin URL
        const casbinUrl = `/casbin?token=${encodeURIComponent(token)}`;
        
        // 在新标签页中打开
        window.open(casbinUrl, '_blank');
        
        Utils.showNotification('正在打开Casbin权限管理器...', 'info');
    },

    // 检查认证状态
    checkAuthState() {
        // 监听认证状态变化
        setInterval(() => {
            const token = localStorage.getItem('jwt_token');
            if (!token && document.getElementById('app-page').classList.contains('active')) {
                Auth.clearAuth();
                Auth.showLogin();
                Utils.showNotification('会话已过期，请重新登录', 'error');
            }
        }, 60000); // 每分钟检查一次
    },

    // 设置导航
    setupNavigation() {
        const navItems = document.querySelectorAll('.nav-item');
        
        navItems.forEach(item => {
            item.addEventListener('click', (e) => {
                e.preventDefault();
                
                // 更新活动状态
                navItems.forEach(nav => nav.classList.remove('active'));
                item.classList.add('active');
                
                // 获取页面名称
                const page = item.dataset.page;
                
                // 切换页面
                this.switchPage(page);
            });
        });
    },

    // 切换页面
    switchPage(page) {
        // 隐藏所有页面
        document.querySelectorAll('.content-page').forEach(pageEl => {
            pageEl.classList.remove('active');
        });
        
        // 显示目标页面
        const targetPage = document.getElementById(`${page}-page`);
        if (targetPage) {
            targetPage.classList.add('active');
            
            // 更新页面标题
            const pageTitle = document.getElementById('page-title');
            const pageNames = {
                dashboard: '仪表板',
                users: '用户管理',
                roles: '角色管理',
                companies: '公司管理',
                permissions: '权限管理',
                articles: '文章管理'
            };
            pageTitle.textContent = pageNames[page] || page;
            
            // 触发页面切换事件
            document.dispatchEvent(new CustomEvent('pageChanged', {
                detail: { page }
            }));
            
            // 确保相应模块已初始化
            this.ensureModuleInitialized(page);
        }
    },
    
    // 确保模块已初始化
    ensureModuleInitialized(page) {
        // 根据页面初始化相应的模块
        switch(page) {
            case 'users':
                if (typeof Users !== 'undefined' && typeof Users.init === 'function') {
                    Users.init();
                }
                break;
            case 'roles':
                if (typeof Roles !== 'undefined' && typeof Roles.init === 'function') {
                    Roles.init();
                }
                break;
            case 'companies':
                if (typeof Companies !== 'undefined' && typeof Companies.init === 'function') {
                    Companies.init();
                }
                break;
            case 'dashboard':
                if (typeof Dashboard !== 'undefined' && typeof Dashboard.init === 'function') {
                    Dashboard.init();
                }
                break;
            case 'articles':
                if (typeof Articles !== 'undefined' && typeof Articles.init === 'function') {
                    Articles.init();
                }
                break;
        }
    },

    // 切换侧边栏
    toggleSidebar() {
        const sidebar = document.querySelector('.sidebar');
        const isCollapsed = sidebar.style.width === '64px' || sidebar.offsetWidth === 64;
        
        if (isCollapsed) {
            sidebar.style.width = '250px';
            document.querySelectorAll('.nav-item span').forEach(span => {
                span.style.display = 'inline';
            });
            document.querySelector('.sidebar-header h2').style.display = 'block';
            document.querySelector('.sidebar-header p').style.display = 'block';
        } else {
            sidebar.style.width = '64px';
            document.querySelectorAll('.nav-item span').forEach(span => {
                span.style.display = 'none';
            });
            document.querySelector('.sidebar-header h2').style.display = 'none';
            document.querySelector('.sidebar-header p').style.display = 'none';
        }
    },

    // 切换用户菜单
    toggleUserMenu() {
        // 这里可以添加用户菜单功能
        Utils.showNotification('用户菜单功能开发中', 'info');
    },

    // 显示加载
    showLoading() {
        document.getElementById('loading').classList.add('active');
    },

    // 隐藏加载
    hideLoading() {
        document.getElementById('loading').classList.remove('active');
    }
};

// 添加通知样式
const addNotificationStyles = () => {
    const style = document.createElement('style');
    style.textContent = `
        .notification {
            position: fixed;
            top: 20px;
            right: 20px;
            background: white;
            border-radius: 8px;
            box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
            padding: 16px;
            display: flex;
            align-items: center;
            justify-content: space-between;
            min-width: 300px;
            max-width: 400px;
            z-index: 10000;
            animation: slideInRight 0.3s ease;
            border-left: 4px solid #4f46e5;
        }
        
        .notification-success {
            border-left-color: #10b981;
        }
        
        .notification-error {
            border-left-color: #ef4444;
        }
        
        .notification-info {
            border-left-color: #3b82f6;
        }
        
        .notification-content {
            display: flex;
            align-items: center;
            gap: 12px;
            flex: 1;
        }
        
        .notification-content i {
            font-size: 20px;
        }
        
        .notification-success .notification-content i {
            color: #10b981;
        }
        
        .notification-error .notification-content i {
            color: #ef4444;
        }
        
        .notification-info .notification-content i {
            color: #3b82f6;
        }
        
        .notification-close {
            background: none;
            border: none;
            color: #94a3b8;
            cursor: pointer;
            padding: 4px;
            margin-left: 12px;
        }
        
        .notification-close:hover {
            color: #64748b;
        }
        
        @keyframes slideInRight {
            from {
                transform: translateX(100%);
                opacity: 0;
            }
            to {
                transform: translateX(0);
                opacity: 1;
            }
        }
        
        .badge {
            display: inline-block;
            padding: 4px 8px;
            background: #e0e7ff;
            color: #4f46e5;
            border-radius: 12px;
            font-size: 12px;
            font-weight: 500;
        }
    `;
    document.head.appendChild(style);
};

// 初始化应用
document.addEventListener('DOMContentLoaded', () => {
    addNotificationStyles();
    App.init();
});
