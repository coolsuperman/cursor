// 全局变量
let currentURL = '';
let analysisResult = null;
let selectedRules = {};
let currentTaskID = null;
let statusCheckInterval = null;
let currentSessionID = null; // 当前会话ID

// DOM元素
const urlForm = document.getElementById('url-form');
const targetUrlInput = document.getElementById('target-url');
const urlSpinner = document.getElementById('url-spinner');
const elementList = document.getElementById('element-list');
const selectedRulesList = document.getElementById('selected-rules');
const startCrawlButton = document.getElementById('start-crawl');
const crawlSpinner = document.getElementById('crawl-spinner');
const backToUrlButton = document.getElementById('back-to-url');
const backToRulesButton = document.getElementById('back-to-rules');
const crawlProgress = document.getElementById('crawl-progress');
const resultStatus = document.getElementById('result-status');
const resultStats = document.getElementById('result-stats');
const totalItems = document.getElementById('total-items');
const timeElapsed = document.getElementById('time-elapsed');
const memoryUsage = document.getElementById('memory-usage');
const resultPreview = document.getElementById('result-preview');
const previewHeaders = document.getElementById('preview-headers');
const previewBody = document.getElementById('preview-body');
const downloadResultButton = document.getElementById('download-result');

// 登录相关DOM元素
const loginModeSwitch = document.getElementById('login-mode-switch');
const loginModePanel = document.getElementById('login-mode-panel');
const loginUrlForm = document.getElementById('login-url-form');
const loginTargetUrlInput = document.getElementById('login-target-url');
const loginUrlSpinner = document.getElementById('login-url-spinner');
const existingSessionIdInput = document.getElementById('existing-session-id');
const checkSessionButton = document.getElementById('check-session-btn');

// 步骤元素
const step1 = document.getElementById('step-1');
const step2 = document.getElementById('step-2');
const step3 = document.getElementById('step-3');

// 面板元素
const urlInputPanel = document.getElementById('url-input-panel');
const ruleConfigPanel = document.getElementById('rule-config-panel');
const resultPanel = document.getElementById('result-panel');

// 初始化
document.addEventListener('DOMContentLoaded', () => {
    // URL表单提交
    urlForm.addEventListener('submit', handleUrlSubmit);
    
    // 返回按钮
    backToUrlButton.addEventListener('click', goToUrlInput);
    backToRulesButton.addEventListener('click', goToRuleConfig);
    
    // 开始爬取按钮
    startCrawlButton.addEventListener('click', startCrawling);
    
    // 登录模式切换
    loginModeSwitch.addEventListener('change', toggleLoginMode);
    
    // 登录URL表单提交
    loginUrlForm.addEventListener('submit', handleLoginUrlSubmit);
    
    // 检查会话按钮
    checkSessionButton.addEventListener('click', checkExistingSession);
    
    // 检查URL参数中是否有会话ID
    const urlParams = new URLSearchParams(window.location.search);
    const sessionId = urlParams.get('session_id');
    if (sessionId) {
        currentSessionID = sessionId;
        checkSessionStatus(sessionId);
    }
});

// 处理URL提交
async function handleUrlSubmit(e) {
    e.preventDefault();
    
    const url = targetUrlInput.value.trim();
    if (!isValidUrl(url)) {
        targetUrlInput.classList.add('is-invalid');
        return;
    }
    
    targetUrlInput.classList.remove('is-invalid');
    currentURL = url;
    
    // 显示加载状态
    urlSpinner.classList.remove('d-none');
    targetUrlInput.disabled = true;
    urlForm.querySelector('button').disabled = true;
    
    try {
        // 发送分析请求
        const response = await fetch('/api/analyze', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ url })
        });
        
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const data = await response.json();
        
        if (data.status === 'success') {
            analysisResult = data.elements;
            renderElementList();
            goToRuleConfig();
        } else {
            showError(`分析失败: ${data.message}`);
        }
    } catch (error) {
        showError(`请求错误: ${error.message}`);
    } finally {
        // 恢复表单状态
        urlSpinner.classList.add('d-none');
        targetUrlInput.disabled = false;
        urlForm.querySelector('button').disabled = false;
    }
}

// 处理登录URL提交
async function handleLoginUrlSubmit(e) {
    e.preventDefault();
    
    const url = loginTargetUrlInput.value.trim();
    if (!isValidUrl(url)) {
        loginTargetUrlInput.classList.add('is-invalid');
        return;
    }
    
    loginTargetUrlInput.classList.remove('is-invalid');
    
    // 显示加载状态
    loginUrlSpinner.classList.remove('d-none');
    loginTargetUrlInput.disabled = true;
    loginUrlForm.querySelector('button').disabled = true;
    
    try {
        // 发送登录初始化请求
        const response = await fetch('/api/login-init', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ url })
        });
        
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const data = await response.json();
        
        if (data.status === 'success') {
            // 保存会话ID
            currentSessionID = data.session_id;
            
            // 跳转到登录代理页
            window.location.href = data.login_url;
        } else {
            showError(`登录初始化失败: ${data.message}`);
        }
    } catch (error) {
        showError(`请求错误: ${error.message}`);
    } finally {
        // 恢复表单状态
        loginUrlSpinner.classList.add('d-none');
        loginTargetUrlInput.disabled = false;
        loginUrlForm.querySelector('button').disabled = false;
    }
}

// 切换登录模式
function toggleLoginMode() {
    if (loginModeSwitch.checked) {
        // 切换到登录模式
        urlForm.classList.add('d-none');
        loginModePanel.classList.remove('d-none');
    } else {
        // 切换到标准模式
        urlForm.classList.remove('d-none');
        loginModePanel.classList.add('d-none');
    }
}

// 检查现有会话
async function checkExistingSession() {
    const sessionId = existingSessionIdInput.value.trim();
    if (!sessionId) {
        alert('请输入会话ID');
        return;
    }
    
    await checkSessionStatus(sessionId);
}

// 检查会话状态
async function checkSessionStatus(sessionId) {
    try {
        const response = await fetch(`/api/login-status/${sessionId}`);
        const data = await response.json();
        
        if (data.status === 'success' && data.logged_in) {
            // 会话有效
            currentSessionID = sessionId;
            
            // 显示会话信息
            const minutes = Math.floor(data.remaining_seconds / 60);
            const seconds = data.remaining_seconds % 60;
            
            alert(`会话状态: 有效\n剩余时间: ${minutes}分${seconds}秒`);
            
            // 切换到标准模式
            loginModeSwitch.checked = false;
            toggleLoginMode();
            
            // 更新UI，显示会话状态
            const sessionInfo = document.createElement('div');
            sessionInfo.className = 'alert alert-success mt-3';
            sessionInfo.innerHTML = `
                <p><strong>已使用登录会话</strong></p>
                <p>会话ID: <code>${sessionId}</code></p>
                <p>剩余时间: ${minutes}分${seconds}秒</p>
            `;
            
            // 添加到URL表单下方
            urlForm.parentNode.insertBefore(sessionInfo, urlForm.nextSibling);
        } else {
            // 会话无效
            alert('会话状态: 已过期或无效');
            currentSessionID = null;
        }
    } catch (error) {
        console.error('Error:', error);
        alert('检查会话状态失败');
    }
}

// 渲染元素列表
function renderElementList() {
    elementList.innerHTML = '';
    selectedRules = {};
    selectedRulesList.innerHTML = '<div class="alert alert-info">请从上方列表选择元素</div>';
    startCrawlButton.disabled = true;
    
    // 处理不同类型的元素
    const elementTypes = {
        'text': '文本',
        'links': '链接',
        'images': '图片',
        'tables': '表格',
        'lists': '列表',
        'headings': '标题'
    };
    
    for (const [type, label] of Object.entries(elementTypes)) {
        if (analysisResult[type] && analysisResult[type].length > 0) {
            // 添加分类标题
            const typeHeader = document.createElement('div');
            typeHeader.className = 'list-group-item list-group-item-secondary';
            typeHeader.textContent = `${label}元素`;
            elementList.appendChild(typeHeader);
            
            // 添加元素项
            analysisResult[type].forEach((element, index) => {
                const item = document.createElement('div');
                item.className = 'list-group-item element-item';
                item.dataset.type = type;
                item.dataset.index = index;
                
                const content = `
                    <div class="d-flex justify-content-between align-items-center">
                        <div>
                            <strong>${element.description}</strong>
                            <span class="element-count ms-2">${element.count}个</span>
                        </div>
                        <div class="form-check">
                            <input class="form-check-input" type="checkbox" id="element-${type}-${index}">
                        </div>
                    </div>
                    <div class="element-selector">${element.selector}</div>
                    ${element.example ? `<div class="element-example">示例: ${element.example}</div>` : ''}
                `;
                
                item.innerHTML = content;
                
                // 添加点击事件
                item.addEventListener('click', (e) => {
                    // 如果点击的是复选框，不处理
                    if (e.target.type === 'checkbox') return;
                    
                    const checkbox = item.querySelector('input[type="checkbox"]');
                    checkbox.checked = !checkbox.checked;
                    
                    // 触发change事件
                    const event = new Event('change');
                    checkbox.dispatchEvent(event);
                });
                
                // 复选框change事件
                const checkbox = item.querySelector('input[type="checkbox"]');
                checkbox.addEventListener('change', () => {
                    if (checkbox.checked) {
                        item.classList.add('selected');
                        addSelectedRule(type, index);
                    } else {
                        item.classList.remove('selected');
                        removeSelectedRule(type, index);
                    }
                    
                    // 更新开始爬取按钮状态
                    updateStartCrawlButton();
                });
                
                elementList.appendChild(item);
            });
        }
    }
}

// 添加选中的规则
function addSelectedRule(type, index) {
    const element = analysisResult[type][index];
    const ruleId = `${type}-${index}`;
    
    // 创建规则项
    const ruleItem = document.createElement('div');
    ruleItem.className = 'rule-item';
    ruleItem.id = `rule-${ruleId}`;
    
    const content = `
        <div class="rule-header">
            <div class="rule-name">${element.description}</div>
            <div class="rule-actions">
                <button type="button" class="btn btn-sm btn-outline-danger" data-rule-id="${ruleId}">
                    <i class="bi bi-x"></i> 移除
                </button>
            </div>
        </div>
        <div class="rule-selector">${element.selector}</div>
        <div class="mb-3">
            <label class="form-label">数据类型</label>
            <select class="form-select form-select-sm" data-rule-id="${ruleId}-type">
                <option value="text" selected>文本</option>
                <option value="html">HTML</option>
                <option value="attr">属性值</option>
            </select>
        </div>
        <div class="mb-3 d-none" id="attr-${ruleId}">
            <label class="form-label">属性名</label>
            <input type="text" class="form-control form-control-sm" data-rule-id="${ruleId}-attr" placeholder="例如: href, src, alt">
        </div>
        <div class="mb-3">
            <label class="form-label">字段名</label>
            <input type="text" class="form-control form-control-sm" data-rule-id="${ruleId}-field" value="${getDefaultFieldName(element.description)}">
        </div>
    `;
    
    ruleItem.innerHTML = content;
    
    // 如果是第一个规则，清空提示
    if (Object.keys(selectedRules).length === 0) {
        selectedRulesList.innerHTML = '';
    }
    
    selectedRulesList.appendChild(ruleItem);
    
    // 添加到选中规则
    selectedRules[ruleId] = {
        type: type,
        index: index,
        selector: element.selector,
        description: element.description,
        extractType: 'text',
        attr: '',
        fieldName: getDefaultFieldName(element.description)
    };
    
    // 添加事件监听
    const removeButton = ruleItem.querySelector('.rule-actions button');
    removeButton.addEventListener('click', () => {
        // 取消对应的复选框
        const checkbox = document.getElementById(`element-${ruleId}`);
        if (checkbox) {
            checkbox.checked = false;
            checkbox.closest('.element-item').classList.remove('selected');
        }
        
        removeSelectedRule(type, index);
        updateStartCrawlButton();
    });
    
    // 类型选择变化
    const typeSelect = ruleItem.querySelector(`[data-rule-id="${ruleId}-type"]`);
    typeSelect.addEventListener('change', () => {
        const attrDiv = document.getElementById(`attr-${ruleId}`);
        if (typeSelect.value === 'attr') {
            attrDiv.classList.remove('d-none');
        } else {
            attrDiv.classList.add('d-none');
        }
        
        selectedRules[ruleId].extractType = typeSelect.value;
    });
    
    // 属性输入变化
    const attrInput = ruleItem.querySelector(`[data-rule-id="${ruleId}-attr"]`);
    if (attrInput) {
        attrInput.addEventListener('input', () => {
            selectedRules[ruleId].attr = attrInput.value;
        });
    }
    
    // 字段名输入变化
    const fieldInput = ruleItem.querySelector(`[data-rule-id="${ruleId}-field"]`);
    if (fieldInput) {
        fieldInput.addEventListener('input', () => {
            selectedRules[ruleId].fieldName = fieldInput.value;
        });
    }
}

// 移除选中的规则
function removeSelectedRule(type, index) {
    const ruleId = `${type}-${index}`;
    const ruleItem = document.getElementById(`rule-${ruleId}`);
    
    if (ruleItem) {
        ruleItem.remove();
    }
    
    delete selectedRules[ruleId];
    
    // 如果没有规则，显示提示
    if (Object.keys(selectedRules).length === 0) {
        selectedRulesList.innerHTML = '<div class="alert alert-info">请从上方列表选择元素</div>';
    }
}

// 更新开始爬取按钮状态
function updateStartCrawlButton() {
    startCrawlButton.disabled = Object.keys(selectedRules).length === 0;
}

// 开始爬取
async function startCrawling() {
    // 显示加载状态
    crawlSpinner.classList.remove('d-none');
    startCrawlButton.disabled = true;
    
    // 准备规则数据
    const rules = {};
    for (const [ruleId, rule] of Object.entries(selectedRules)) {
        rules[rule.fieldName] = {
            selector: rule.selector,
            type: rule.extractType,
            attr: rule.attr
        };
    }
    
    // 准备请求数据
    const requestData = {
        url: currentURL,
        rules: rules,
        config: {
            max_concurrent: 5,
            chunk_size: 1000,
            timeout: 30
        }
    };
    
    // 如果有会话ID，添加到请求中
    if (currentSessionID) {
        requestData.session_id = currentSessionID;
    }
    
    try {
        // 发送爬取请求
        const response = await fetch('/api/crawl', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(requestData)
        });
        
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const data = await response.json();
        
        if (data.status === 'accepted') {
            currentTaskID = data.task_id;
            goToResultPanel();
            startStatusCheck();
        } else {
            showError(`爬取任务创建失败: ${data.message}`);
        }
    } catch (error) {
        showError(`请求错误: ${error.message}`);
    } finally {
        // 恢复按钮状态
        crawlSpinner.classList.add('d-none');
        startCrawlButton.disabled = false;
    }
}

// 开始状态检查
function startStatusCheck() {
    // 清除之前的定时器
    if (statusCheckInterval) {
        clearInterval(statusCheckInterval);
    }
    
    // 设置状态检查
    statusCheckInterval = setInterval(checkTaskStatus, 1000);
}

// 检查任务状态
async function checkTaskStatus() {
    if (!currentTaskID) return;
    
    try {
        const response = await fetch(`/api/status/${currentTaskID}`);
        
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const data = await response.json();
        
        // 更新进度条
        crawlProgress.style.width = `${data.progress}%`;
        
        // 更新状态
        switch (data.status) {
            case 'pending':
                resultStatus.className = 'alert alert-info';
                resultStatus.textContent = '任务正在等待处理...';
                break;
            case 'running':
                resultStatus.className = 'alert alert-primary';
                resultStatus.textContent = `任务正在执行中 (${Math.round(data.progress)}%)...`;
                break;
            case 'completed':
                resultStatus.className = 'alert alert-success';
                resultStatus.textContent = '任务已完成！';
                
                // 停止状态检查
                clearInterval(statusCheckInterval);
                statusCheckInterval = null;
                
                // 显示结果
                showTaskResult(data);
                break;
            case 'failed':
                resultStatus.className = 'alert alert-danger';
                resultStatus.textContent = `任务失败: ${data.error}`;
                
                // 停止状态检查
                clearInterval(statusCheckInterval);
                statusCheckInterval = null;
                break;
        }
    } catch (error) {
        console.error('状态检查错误:', error);
    }
}

// 显示任务结果
function showTaskResult(data) {
    // 显示统计信息
    resultStats.classList.remove('d-none');
    totalItems.textContent = data.stats.total_items;
    timeElapsed.textContent = `${data.stats.time_elapsed.toFixed(1)}s`;
    memoryUsage.textContent = `${data.stats.memory_usage_mb.toFixed(1)} MB`;
    
    // 启用下载按钮
    downloadResultButton.classList.remove('d-none');
    downloadResultButton.href = `/api/download/${data.file_id}`;
    
    // TODO: 添加数据预览功能
    // 这需要额外的API端点来获取预览数据
}

// 切换到规则配置面板
function goToRuleConfig() {
    // 更新步骤
    step1.classList.add('completed');
    step2.classList.add('active');
    step3.classList.remove('active');
    
    // 切换面板
    urlInputPanel.classList.remove('active');
    ruleConfigPanel.classList.add('active');
    resultPanel.classList.remove('active');
}

// 切换到URL输入面板
function goToUrlInput() {
    // 更新步骤
    step1.classList.add('active');
    step2.classList.remove('active');
    step3.classList.remove('active');
    
    // 切换面板
    urlInputPanel.classList.add('active');
    ruleConfigPanel.classList.remove('active');
    resultPanel.classList.remove('active');
}

// 切换到结果面板
function goToResultPanel() {
    // 更新步骤
    step1.classList.add('completed');
    step2.classList.add('completed');
    step3.classList.add('active');
    
    // 切换面板
    urlInputPanel.classList.remove('active');
    ruleConfigPanel.classList.remove('active');
    resultPanel.classList.add('active');
    
    // 重置结果面板
    crawlProgress.style.width = '0%';
    resultStatus.className = 'alert alert-info';
    resultStatus.textContent = '任务正在处理中...';
    resultStats.classList.add('d-none');
    resultPreview.classList.add('d-none');
    downloadResultButton.classList.add('d-none');
}

// 显示错误信息
function showError(message) {
    alert(message);
}

// 验证URL
function isValidUrl(string) {
    try {
        new URL(string);
        return true;
    } catch (_) {
        return false;
    }
}

// 获取默认字段名
function getDefaultFieldName(description) {
    // 将描述转换为驼峰命名
    return description
        .toLowerCase()
        .replace(/[^\w\s]/g, '')
        .split(/\s+/)
        .map((word, index) => {
            if (index === 0) {
                return word;
            }
            return word.charAt(0).toUpperCase() + word.slice(1);
        })
        .join('');
}