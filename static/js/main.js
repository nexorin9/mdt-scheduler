// MDT Scheduler - 前端交互逻辑

const API_BASE = '/api';

// 工具函数
function showToast(message, type = 'success') {
    const container = document.getElementById('toast-container') || createToastContainer();
    const toast = document.createElement('div');
    toast.className = `toast ${type}`;
    toast.innerHTML = `
        <span class="toast-icon">${type === 'success' ? '✓' : type === 'error' ? '✕' : '⚠'}</span>
        <span class="toast-message">${message}</span>
    `;
    container.appendChild(toast);

    setTimeout(() => {
        toast.style.animation = 'slideOut 0.3s ease forwards';
        setTimeout(() => toast.remove(), 300);
    }, 3000);
}

function createToastContainer() {
    const container = document.createElement('div');
    container.id = 'toast-container';
    container.className = 'toast-container';
    document.body.appendChild(container);
    return container;
}

function showLoading(element) {
    element.innerHTML = `
        <div class="loading">
            <div class="spinner"></div>
        </div>
    `;
}

function formatDate(dateStr) {
    if (!dateStr) return '-';
    const date = new Date(dateStr);
    return date.toLocaleString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit'
    });
}

function formatDuration(minutes) {
    if (!minutes) return '-';
    const hours = Math.floor(minutes / 60);
    const mins = minutes % 60;
    if (hours > 0) {
        return `${hours}小时${mins > 0 ? mins + '分钟' : ''}`;
    }
    return `${mins}分钟`;
}

function getUrgencyLabel(urgency) {
    switch (urgency) {
        case 3: return '<span class="priority-high">紧急</span>';
        case 2: return '<span class="priority-medium">普通</span>';
        case 1: return '<span class="priority-low">低</span>';
        default: return '-';
    }
}

function getStatusBadge(status) {
    switch (status) {
        case 'pending': return '<span class="badge badge-pending">待排程</span>';
        case 'scheduled': return '<span class="badge badge-scheduled">已排程</span>';
        case 'conflict': return '<span class="badge badge-conflict">冲突</span>';
        default: return `<span class="badge">${status || '-'}</span>`;
    }
}

// API 请求封装
async function apiRequest(url, options = {}) {
    try {
        const response = await fetch(`${API_BASE}${url}`, {
            headers: {
                'Content-Type': 'application/json',
                ...options.headers
            },
            ...options
        });

        if (!response.ok) {
            const error = await response.json();
            throw new Error(error.error || '请求失败');
        }

        // 处理 HTML 响应（如甘特图）
        if (response.headers.get('content-type')?.includes('text/html')) {
            return await response.text();
        }

        return await response.json();
    } catch (error) {
        console.error('API 请求错误:', error);
        throw error;
    }
}

// 加载申请列表
async function loadApplications() {
    const container = document.getElementById('applications-list');
    if (!container) return;

    showLoading(container);

    try {
        const data = await apiRequest('/applications');
        renderApplications(data.applications || [], container);
    } catch (error) {
        container.innerHTML = `
            <div class="empty-state">
                <div class="icon">⚠</div>
                <h3>加载失败</h3>
                <p>${error.message}</p>
            </div>
        `;
    }
}

function renderApplications(applications, container) {
    if (!applications || applications.length === 0) {
        container.innerHTML = `
            <div class="empty-state">
                <div class="icon">📋</div>
                <h3>暂无申请</h3>
                <p>当前没有待排程的MDT申请</p>
            </div>
        `;
        return;
    }

    container.innerHTML = `
        <table>
            <thead>
                <tr>
                    <th>申请ID</th>
                    <th>患者ID</th>
                    <th>申请科室</th>
                    <th>会诊专家</th>
                    <th>优先级</th>
                    <th>状态</th>
                    <th>申请日期</th>
                    <th>操作</th>
                </tr>
            </thead>
            <tbody>
                ${applications.map(app => `
                    <tr>
                        <td>${app.id || '-'}</td>
                        <td>${app.patientId || '-'}</td>
                        <td>${(app.requestedDepartments || []).join(', ') || '-'}</td>
                        <td>${(app.requestedExperts || []).join(', ') || '-'}</td>
                        <td>${getUrgencyLabel(app.urgency)}</td>
                        <td>${getStatusBadge(app.status)}</td>
                        <td>${formatDate(app.applicationDate)}</td>
                        <td>
                            <button class="btn btn-sm btn-outline" onclick="viewApplicationDetail('${app.id}')">详情</button>
                        </td>
                    </tr>
                `).join('')}
            </tbody>
        </table>
    `;
}

// 查看申请详情
async function viewApplicationDetail(appId) {
    try {
        const data = await apiRequest('/applications');
        const app = (data.applications || []).find(a => a.id === appId);

        if (!app) {
            showToast('未找到申请', 'error');
            return;
        }

        alert(`申请详情:\n\n申请ID: ${app.id}\n患者ID: ${app.patientId}\n会诊专家: ${(app.requestedExperts || []).join(', ') || '-'}\n申请科室: ${(app.requestedDepartments || []).join(', ') || '-'}\n优先级: ${app.urgency}\n状态: ${app.status}\n申请日期: ${formatDate(app.applicationDate)}`);
    } catch (error) {
        showToast('加载详情失败: ' + error.message, 'error');
    }
}

// 加载统计数据
async function loadDashboard() {
    const container = document.getElementById('dashboard-stats');
    if (!container) return;

    showLoading(container);

    try {
        const data = await apiRequest('/dashboard');
        renderDashboard(data);
    } catch (error) {
        container.innerHTML = `
            <div class="empty-state">
                <div class="icon">⚠</div>
                <h3>加载失败</h3>
                <p>${error.message}</p>
            </div>
        `;
    }
}

function renderDashboard(data) {
    const container = document.getElementById('dashboard-stats');
    if (!container) return;

    container.innerHTML = `
        <div class="stats-grid">
            <div class="stat-card">
                <div class="stat-icon">📋</div>
                <div class="stat-value">${data.total_applications || 0}</div>
                <div class="stat-label">总申请数</div>
            </div>
            <div class="stat-card">
                <div class="stat-icon">✓</div>
                <div class="stat-value">${data.scheduled_count || 0}</div>
                <div class="stat-label">已排程</div>
            </div>
            <div class="stat-card">
                <div class="stat-icon">⚠</div>
                <div class="stat-value">${data.unscheduled_count || 0}</div>
                <div class="stat-label">未排程</div>
            </div>
            <div class="stat-card">
                <div class="stat-icon">⏱</div>
                <div class="stat-value">${data.avg_duration?.toFixed(1) || 0}</div>
                <div class="stat-label">平均时长(分钟)</div>
            </div>
            <div class="stat-card">
                <div class="stat-icon">📊</div>
                <div class="stat-value">${data.solutions_count || 0}</div>
                <div class="stat-label">求解次数</div>
            </div>
        </div>

        <div class="card" style="margin-top: 1.5rem;">
            <div class="card-header">
                <span class="card-title">科室会诊分布</span>
            </div>
            <div id="dept-chart" class="chart-container">
                ${renderDeptChart(data.department_counts || [])}
            </div>
        </div>

        <div class="card" style="margin-top: 1.5rem;">
            <div class="card-header">
                <span class="card-title">专家会诊分布</span>
            </div>
            <div id="expert-chart" class="chart-container">
                ${renderExpertChart(data.expert_counts || [])}
            </div>
        </div>
    `;
}

function renderDeptChart(deptCounts) {
    if (!deptCounts || deptCounts.length === 0) {
        return '<p style="text-align: center; color: var(--text-secondary);">暂无数据</p>';
    }

    const maxCount = Math.max(...deptCounts.map(d => d.count), 1);
    const colors = ['#e57373', '#64b5f6', '#81c784', '#ffb74d', '#ba68c8', '#4dd0e1'];

    return `
        <div style="display: flex; flex-direction: column; gap: 0.75rem;">
            ${deptCounts.map((dept, i) => `
                <div style="display: flex; align-items: center; gap: 1rem;">
                    <span style="width: 100px; font-weight: 500;">${dept.department_id}</span>
                    <div style="flex: 1; background: #f0f0f0; border-radius: 4px; overflow: hidden;">
                        <div style="width: ${(dept.count / maxCount) * 100}%; background: ${colors[i % colors.length]}; height: 24px; border-radius: 4px;"></div>
                    </div>
                    <span style="width: 40px; text-align: right;">${dept.count}</span>
                </div>
            `).join('')}
        </div>
    `;
}

function renderExpertChart(expertCounts) {
    if (!expertCounts || expertCounts.length === 0) {
        return '<p style="text-align: center; color: var(--text-secondary);">暂无数据</p>';
    }

    const maxCount = Math.max(...expertCounts.map(e => e.count), 1);
    const colors = ['#7986cb', '#4db6ac', '#ff8a65', '#aed581', '#4dd0e1', '#f06292'];

    return `
        <div style="display: flex; flex-direction: column; gap: 0.75rem;">
            ${expertCounts.map((exp, i) => `
                <div style="display: flex; align-items: center; gap: 1rem;">
                    <span style="width: 100px; font-weight: 500;">${exp.expert_id}</span>
                    <div style="flex: 1; background: #f0f0f0; border-radius: 4px; overflow: hidden;">
                        <div style="width: ${(exp.count / maxCount) * 100}%; background: ${colors[i % colors.length]}; height: 24px; border-radius: 4px;"></div>
                    </div>
                    <span style="width: 40px; text-align: right;">${exp.count}</span>
                </div>
            `).join('')}
        </div>
    `;
}

// 执行排程求解
async function runSolve(timeout = 60, maxSolutions = 10) {
    const resultContainer = document.getElementById('solve-result');
    if (resultContainer) {
        showLoading(resultContainer);
        resultContainer.innerHTML = '<div class="loading"><div class="spinner"></div><p style="margin-top: 1rem;">正在求解中，请稍候...</p></div>';
    }

    try {
        const response = await fetch(`${API_BASE}/solve`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({})
        });

        const data = await response.json();

        if (!response.ok) {
            throw new Error(data.error || '求解失败');
        }

        if (resultContainer) {
            renderSolveResult(data, resultContainer);
        }

        showToast(`求解完成！找到 ${data.solutions?.length || 0} 个解，耗时 ${data.solving_time || '-'}`);

        return data;
    } catch (error) {
        if (resultContainer) {
            resultContainer.innerHTML = `
                <div class="empty-state">
                    <div class="icon">✕</div>
                    <h3>求解失败</h3>
                    <p>${error.message}</p>
                </div>
            `;
        }
        showToast('求解失败: ' + error.message, 'error');
        throw error;
    }
}

function renderSolveResult(data, container) {
    const hasSolutions = data.solutions && data.solutions.length > 0;

    container.innerHTML = `
        <div class="card">
            <div class="card-header">
                <span class="card-title">求解结果</span>
                <span class="badge ${hasSolutions ? 'badge-scheduled' : 'badge-conflict'}">
                    ${hasSolutions ? `找到 ${data.solutions.length} 个解` : '无解'}
                </span>
            </div>

            <div style="margin-bottom: 1.5rem;">
                <p><strong>求解时间:</strong> ${data.solving_time || '-'}</p>
                <p><strong>搜索节点数:</strong> ${data.nodes_explored || '-'}</p>
                <p><strong>已排程会诊数:</strong> ${data.statistics?.scheduledCount || 0}</p>
                <p><strong>未排程申请数:</strong> ${data.unscheduled?.length || 0}</p>
            </div>

            ${hasSolutions ? `
                <div style="margin-bottom: 1rem;">
                    <button class="btn btn-primary" onclick="viewGantt('${data.solution_id}')">
                        📊 查看甘特图
                    </button>
                </div>

                <details style="margin-top: 1rem;">
                    <summary style="cursor: pointer; font-weight: 500;">查看详细解</summary>
                    <div style="margin-top: 1rem; max-height: 400px; overflow-y: auto;">
                        ${data.solutions.map((sol, i) => `
                            <div style="margin-bottom: 1rem; padding: 1rem; background: #f8f9fa; border-radius: 4px;">
                                <strong>解 ${i + 1}</strong> (违反 ${sol.violations || 0} 个软约束)
                                ${sol.isOptimal ? '<span class="badge badge-scheduled" style="margin-left: 0.5rem;">最优</span>' : ''}
                                <p style="margin-top: 0.5rem; font-size: 0.875rem; color: var(--text-secondary);">
                                    包含 ${sol.scheduleSlots?.length || 0} 个会诊安排
                                </p>
                            </div>
                        `).join('')}
                    </div>
                </details>
            ` : `
                <div class="empty-state" style="padding: 2rem;">
                    <div class="icon">⚠</div>
                    <h3>未找到可行解</h3>
                    <p>当前约束条件下无法安排所有会诊</p>
                </div>
            `}

            ${data.conflicts && data.conflicts.length > 0 ? `
                <div style="margin-top: 1.5rem;">
                    <details>
                        <summary style="cursor: pointer; font-weight: 500; color: var(--error-color);">
                            查看冲突报告 (${data.conflicts.length} 项)
                        </summary>
                        <div style="margin-top: 1rem;">
                            ${data.conflicts.map(c => `
                                <div style="padding: 0.75rem; background: #ffebee; border-radius: 4px; margin-bottom: 0.5rem;">
                                    <strong>申请: ${c.applicationID}</strong>
                                    <p style="margin-top: 0.25rem; font-size: 0.875rem;">${c.reason}</p>
                                </div>
                            `).join('')}
                        </div>
                    </details>
                </div>
            ` : ''}
        </div>
    `;
}

// 加载甘特图
async function loadGantt(solutionId = null) {
    const container = document.getElementById('gantt-container');
    if (!container) return;

    showLoading(container);

    try {
        const url = solutionId ? `/gantt/${solutionId}` : '/gantt/1';
        const html = await apiRequest(url);

        container.innerHTML = `
            <div class="gantt-wrapper">
                ${html}
            </div>
        `;

        // 添加交互事件
        setupGanttInteractions();
    } catch (error) {
        container.innerHTML = `
            <div class="empty-state">
                <div class="icon">⚠</div>
                <h3>加载失败</h3>
                <p>${error.message}</p>
            </div>
        `;
    }
}

function viewGantt(solutionId) {
    window.location.href = `/schedule.html?id=${solutionId}`;
}

function setupGanttInteractions() {
    const tooltip = document.getElementById('gantt-tooltip');
    if (!tooltip) return;

    document.querySelectorAll('.gantt-mdt-block').forEach(block => {
        block.addEventListener('mouseenter', (e) => {
            const data = e.target.dataset;
            tooltip.innerHTML = `
                <strong>${data.patient || '患者'}</strong><br>
                科室: ${data.department || '-'} <br>
                专家: ${data.expert || '-'} <br>
                时间: ${data.time || '-'} <br>
                时长: ${data.duration || '-'}分钟
            `;
            tooltip.style.display = 'block';
        });

        block.addEventListener('mousemove', (e) => {
            tooltip.style.left = e.pageX + 10 + 'px';
            tooltip.style.top = e.pageY + 10 + 'px';
        });

        block.addEventListener('mouseleave', () => {
            tooltip.style.display = 'none';
        });
    });
}

// 提交申请表单
async function submitApplication(formData) {
    try {
        const response = await fetch(`${API_BASE}/applications`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(formData)
        });

        const data = await response.json();

        if (!response.ok) {
            throw new Error(data.error || '提交失败');
        }

        showToast('申请提交成功！');
        return data;
    } catch (error) {
        showToast('提交失败: ' + error.message, 'error');
        throw error;
    }
}

// 表单验证
function validateApplicationForm(form) {
    const required = ['patientId', 'requestedDepartments'];
    const missing = required.filter(field => !form[field] || form[field].length === 0);

    if (missing.length > 0) {
        showToast(`请填写必填字段: ${missing.join(', ')}`, 'error');
        return false;
    }

    return true;
}

// 页面初始化
document.addEventListener('DOMContentLoaded', () => {
    // 根据页面初始化相应功能
    const page = document.body.dataset.page;

    switch (page) {
        case 'index':
            loadApplications();
            loadDashboard();
            break;
        case 'schedule':
            const urlParams = new URLSearchParams(window.location.search);
            const solutionId = urlParams.get('id');
            loadGantt(solutionId);
            break;
        case 'apply':
            initApplyForm();
            break;
        case 'dashboard':
            loadDashboard();
            break;
    }
});

function initApplyForm() {
    const form = document.getElementById('application-form');
    if (!form) return;

    form.addEventListener('submit', async (e) => {
        e.preventDefault();

        const formData = {
            patientId: document.getElementById('patientId').value,
            requestedDepartments: document.getElementById('requestedDepartments').value.split(',').map(s => s.trim()).filter(Boolean),
            requestedExperts: document.getElementById('requestedExperts').value.split(',').map(s => s.trim()).filter(Boolean),
            urgency: parseInt(document.getElementById('urgency').value) || 2,
            preferredTimeWindows: document.getElementById('preferredTimeWindows').value.split(',').map(s => s.trim()).filter(Boolean),
            status: 'pending'
        };

        if (validateApplicationForm(formData)) {
            try {
                await submitApplication(formData);
                form.reset();
            } catch (error) {
                // 错误已在 submitApplication 中处理
            }
        }
    });
}

// 导出甘特图
function exportGanttCSV() {
    const table = document.querySelector('.gantt-wrapper table');
    if (!table) {
        showToast('暂无甘特图数据可导出', 'warning');
        return;
    }

    const rows = table.querySelectorAll('tr');
    const csv = Array.from(rows).map(row => {
        const cells = row.querySelectorAll('td, th');
        return Array.from(cells).map(cell => `"${cell.textContent.trim()}"`).join(',');
    }).join('\n');

    const blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8;' });
    const link = document.createElement('a');
    link.href = URL.createObjectURL(blob);
    link.download = `mdt-gantt-${new Date().toISOString().split('T')[0]}.csv`;
    link.click();

    showToast('甘特图已导出为 CSV');
}

// 添加 slideOut 动画样式
const style = document.createElement('style');
style.textContent = `
    @keyframes slideOut {
        from {
            transform: translateX(0);
            opacity: 1;
        }
        to {
            transform: translateX(100%);
            opacity: 0;
        }
    }
`;
document.head.appendChild(style);