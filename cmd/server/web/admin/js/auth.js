// 认证模块
const Auth = {
    // 配置
    config: {
        apiUrl: 'http://localhost:8000',
        tokenKey: 'jwt_token', // 与Casbin UI共用同一个token键名
        userKey: 'admin_user'
    },

    // 初始化
    init() {
        this.loadConfig();
        this.bindEvents();
        this.checkAuth();
    },

    // 加载配置
    loadConfig() {
        const savedApiUrl = localStorage.getItem('admin_api_url');
        if (savedApiUrl) {
            this.config.apiUrl = savedApiUrl;
            document.getElementById('api-url').value = savedApiUrl;
        }
    },

    // 绑定事件
    bindEvents() {
        // 登录按钮
        document.getElementById('login-btn').addEventListener('click', () => this.login());

        // 回车登录
        document.getElementById('login-password').addEventListener('keypress', (e) => {
            if (e.key === 'Enter') this.login();
        });

        // 退出登录
        document.getElementById('logout-btn').addEventListener('click', () => this.logout());

        // API地址变更
        document.getElementById('api-url').addEventListener('change', (e) => {
            this.config.apiUrl = e.target.value;
            localStorage.setItem('admin_api_url', e.target.value);
        });
    },

    // 检查认证状态
    checkAuth() {
        const token = localStorage.getItem(this.config.tokenKey);
        const user = localStorage.getItem(this.config.userKey);

        if (token && user) {
            try {
                const userData = JSON.parse(user);
                this.showApp(userData);
                this.loadDashboardData();
            } catch (e) {
                this.clearAuth();
                this.showLogin();
            }
        } else {
            this.showLogin();
        }
    },

    // 显示登录页面
    showLogin() {
        document.getElementById('login-page').classList.add('active');
        document.getElementById('app-page').classList.remove('active');
    },

    // 显示应用页面
    showApp(userData) {
        document.getElementById('login-page').classList.remove('active');
        document.getElementById('app-page').classList.add('active');

        // 更新用户信息
        document.getElementById('current-user').textContent = userData.email || '管理员';
        document.getElementById('user-name').textContent = userData.name || '管理员';

        // 重新初始化导航（确保事件绑定）
        if (typeof App !== 'undefined' && typeof App.setupNavigation === 'function') {
            App.setupNavigation();
        }
    },

    // 登录
    async login() {
        const email = document.getElementById('login-email').value.trim();
        const password = document.getElementById('login-password').value.trim();
        const apiUrl = document.getElementById('api-url').value.trim();

        // 验证输入
        if (!email || !password) {
            this.showError('请输入邮箱和密码');
            return;
        }

        if (!apiUrl) {
            this.showError('请输入API地址');
            return;
        }

        // 更新配置
        this.config.apiUrl = apiUrl;
        localStorage.setItem('admin_api_url', apiUrl);

        // 显示加载
        this.showLoading();

        try {
            // 使用REST API进行登录
            const response = await fetch(`${apiUrl}/v1/login`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    email: email,
                    password: password
                })
            });

            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.message || '登录失败');
            }

            // 获取JWT token
            const token = data.token;
            if (!token) {
                throw new Error('未找到认证令牌');
            }

            // 保存token
            localStorage.setItem(this.config.tokenKey, token);

            // 从token解码用户信息
            const payload = this.decodeToken(token);
            if (!payload || !payload.user_id) {
                throw new Error('无法从token获取用户信息');
            }

            // 保存用户信息
            const userData = {
                id: parseInt(payload.user_id),
                name: payload.name || email.split('@')[0],
                email: email
            };
            localStorage.setItem(this.config.userKey, JSON.stringify(userData));

            // 显示应用
            this.showApp(userData);
            this.loadDashboardData();

        } catch (error) {
            this.showError(error.message || '登录失败，请检查凭证');
        } finally {
            this.hideLoading();
        }
    },

    // 退出登录
    logout() {
        if (confirm('确定要退出登录吗？')) {
            this.clearAuth();
            this.showLogin();
        }
    },

    // 清除认证信息
    clearAuth() {
        // 清除认证token（与Casbin UI共用）
        localStorage.removeItem(this.config.tokenKey);
        
        // 清除用户信息
        localStorage.removeItem(this.config.userKey);
        
        // 清除API URL配置
        localStorage.removeItem('admin_api_url');
    },

    // 显示错误
    showError(message) {
        const errorEl = document.getElementById('login-error');
        errorEl.textContent = message;
        errorEl.style.display = 'block';

        setTimeout(() => {
            errorEl.style.display = 'none';
        }, 5000);
    },

    // 显示加载
    showLoading() {
        document.getElementById('loading').classList.add('active');
    },

    // 隐藏加载
    hideLoading() {
        document.getElementById('loading').classList.remove('active');
    },

    // 加载仪表板数据
    async loadDashboardData() {
        // 这里会调用GraphQL API获取统计数据
        // 暂时留空，将在dashboard.js中实现
    },

    // 获取认证头
    getAuthHeaders() {
        const token = localStorage.getItem(this.config.tokenKey);
        return {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json'
        };
    },

    // 获取当前用户
    getCurrentUser() {
        const user = localStorage.getItem(this.config.userKey);
        return user ? JSON.parse(user) : null;
    },

    // 获取API URL
    getApiUrl() {
        return this.config.apiUrl;
    },

    // 解码JWT token获取用户ID
    decodeToken(token) {
        try {
            // JWT token格式: header.payload.signature
            const parts = token.split('.');
            if (parts.length !== 3) {
                return null;
            }
            
            // Base64解码payload
            const payload = parts[1];
            const decodedPayload = atob(payload.replace(/-/g, '+').replace(/_/g, '/'));
            const payloadObj = JSON.parse(decodedPayload);
            
            return payloadObj;
        } catch (error) {
            return null;
        }
    },

    // 获取当前用户信息
    async getCurrentUserInfo(token) {
        try {
            // 从token解码用户ID
            const payload = this.decodeToken(token);
            if (!payload || !payload.user_id) {
                throw new Error('无法从token获取用户ID');
            }
            
            const userId = payload.user_id;
            const response = await fetch(`${this.config.apiUrl}/v1/users/${userId}`, {
                headers: this.getAuthHeaders()
            });
            
            if (!response.ok) {
                throw new Error(`获取用户信息失败: ${response.status}`);
            }
            
            const data = await response.json();
            return data.data;
        } catch (error) {
            return null;
        }
    }
};

// 初始化认证模块
document.addEventListener('DOMContentLoaded', () => {
    Auth.init();
});
