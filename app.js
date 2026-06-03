const API_BASE = '/api';

async function api(url, options = {}) {
    const res = await fetch(API_BASE + url, {
        headers: { 'Content-Type': 'application/json' },
        ...options
    });
    return await res.json();
}

function showToast(message, type = 'success') {
    const toast = document.getElementById('toast');
    toast.textContent = message;
    toast.className = 'toast ' + type;
    toast.style.display = 'block';
    setTimeout(() => {
        toast.style.display = 'none';
    }, 3000);
}

document.querySelectorAll('.nav-btn').forEach(btn => {
    btn.addEventListener('click', () => {
        document.querySelectorAll('.nav-btn').forEach(b => b.classList.remove('active'));
        document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));
        btn.classList.add('active');
        document.getElementById(btn.dataset.tab).classList.add('active');
        
        if (btn.dataset.tab === 'public') loadPublicArtworks();
        if (btn.dataset.tab === 'students') loadStudents();
        if (btn.dataset.tab === 'artworks') { loadStudentsForSelect(); loadArtworks(); }
        if (btn.dataset.tab === 'scores') { loadArtworksForScore(); }
        if (btn.dataset.tab === 'stats') { loadStudentsForStats(); loadMonthlyStats(); }
    });
});

document.getElementById('student-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const formData = new FormData(e.target);
    const data = Object.fromEntries(formData.entries());
    
    const res = await api('/students', {
        method: 'POST',
        body: JSON.stringify(data)
    });
    
    if (res.code === 0) {
        showToast('学员添加成功');
        e.target.reset();
        loadStudents();
    } else {
        showToast(res.message, 'error');
    }
});

document.getElementById('artwork-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const formData = new FormData(e.target);
    const data = Object.fromEntries(formData.entries());
    data.student_id = parseInt(data.student_id);
    data.is_exhibited = formData.has('is_exhibited');
    
    const res = await api('/artworks', {
        method: 'POST',
        body: JSON.stringify(data)
    });
    
    if (res.code === 0) {
        showToast('作品添加成功');
        e.target.reset();
        loadArtworks();
    } else {
        showToast(res.message, 'error');
    }
});

document.getElementById('score-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const formData = new FormData(e.target);
    const data = Object.fromEntries(formData.entries());
    data.artwork_id = parseInt(data.artwork_id);
    data.shape = parseInt(data.shape);
    data.color = parseInt(data.color);
    data.craftsmanship = parseInt(data.craftsmanship);
    
    const res = await api('/scores', {
        method: 'POST',
        body: JSON.stringify(data)
    });
    
    if (res.code === 0) {
        showToast('评分提交成功，综合分: ' + res.data.average.toFixed(2));
        e.target.reset();
        loadArtworksForScore();
    } else {
        showToast(res.message, 'error');
    }
});

document.getElementById('stats-student').addEventListener('change', async (e) => {
    const studentId = e.target.value;
    if (!studentId) {
        document.getElementById('student-stats').innerHTML = '';
        return;
    }
    
    const res = await api('/stats/student/' + studentId);
    if (res.code === 0) {
        const stats = res.data;
        document.getElementById('student-stats').innerHTML = `
            <div class="stat-item">
                <span class="stat-label">学员昵称</span>
                <span class="stat-value">${stats.nickname}</span>
            </div>
            <div class="stat-item">
                <span class="stat-label">作品数量</span>
                <span class="stat-value">${stats.artwork_count} 件</span>
            </div>
            <div class="stat-item">
                <span class="stat-label">平均评分</span>
                <span class="stat-value">${stats.avg_score ? stats.avg_score.toFixed(2) : '暂无评分'}</span>
            </div>
        `;
    }
});

async function loadStudents() {
    const res = await api('/students');
    if (res.code === 0) {
        const tbody = document.querySelector('#students-table tbody');
        tbody.innerHTML = res.data.map(s => `
            <tr>
                <td>${s.id}</td>
                <td>${s.nickname}</td>
                <td>${s.phone}</td>
                <td><span class="badge stage-${s.study_stage}">${s.study_stage}</span></td>
                <td>${s.enroll_date}</td>
                <td><span class="badge status-${s.status}">${s.status}</span></td>
            </tr>
        `).join('');
    }
}

async function loadStudentsForSelect() {
    const res = await api('/students');
    if (res.code === 0) {
        const options = res.data.map(s => `<option value="${s.id}">${s.nickname}</option>`).join('');
        document.getElementById('artwork-student').innerHTML = '<option value="">请选择学员</option>' + options;
    }
}

async function loadStudentsForStats() {
    const res = await api('/students');
    if (res.code === 0) {
        const options = res.data.map(s => `<option value="${s.id}">${s.nickname}</option>`).join('');
        document.getElementById('stats-student').innerHTML = '<option value="">请选择学员</option>' + options;
    }
}

async function loadArtworks() {
    const res = await api('/artworks');
    if (res.code === 0) {
        const container = document.getElementById('artworks-list');
        container.innerHTML = res.data.map(a => renderArtworkCard(a)).join('');
    }
}

async function loadArtworksForScore() {
    const res = await api('/artworks');
    if (res.code === 0) {
        const options = res.data.map(a => `<option value="${a.id}">${a.student_name} - ${a.title}</option>`).join('');
        document.getElementById('score-artwork').innerHTML = '<option value="">请选择作品</option>' + options;
    }
}

async function loadPublicArtworks() {
    const res = await api('/public');
    if (res.code === 0) {
        const container = document.getElementById('public-list');
        if (!res.data || res.data.length === 0) {
            container.innerHTML = '<p class="empty">暂无符合条件的参展作品</p>';
            return;
        }
        container.innerHTML = res.data.map(a => `
            <div class="artwork-card public">
                ${a.image_url ? `<img src="${a.image_url}" alt="${a.title}" class="artwork-img">` : '<div class="artwork-placeholder">🏺</div>'}
                <div class="artwork-info">
                    <h4>${a.title}</h4>
                    <p>作者：${a.student_name}</p>
                    <p>工艺：${a.craft}</p>
                    <p>完成日期：${a.finish_date}</p>
                    <div class="score-badge">⭐ ${a.average_score.toFixed(2)}</div>
                </div>
            </div>
        `).join('');
    }
}

async function loadMonthlyStats() {
    const res = await api('/stats/monthly-craft');
    if (res.code === 0) {
        const container = document.getElementById('monthly-stats');
        if (!res.data || res.data.length === 0) {
            container.innerHTML = '<p class="empty">本月暂无作品</p>';
            return;
        }
        const total = res.data.reduce((sum, item) => sum + item.count, 0);
        container.innerHTML = res.data.map(s => `
            <div class="stat-item">
                <span class="stat-label">${s.craft}</span>
                <span class="stat-value">${s.count} 件 (${((s.count / total) * 100).toFixed(1)}%)</span>
            </div>
        `).join('') + `
            <div class="stat-item total">
                <span class="stat-label">总计</span>
                <span class="stat-value">${total} 件</span>
            </div>
        `;
    }
}

function renderArtworkCard(a) {
    return `
        <div class="artwork-card">
            ${a.image_url ? `<img src="${a.image_url}" alt="${a.title}" class="artwork-img">` : '<div class="artwork-placeholder">🏺</div>'}
            <div class="artwork-info">
                <h4>${a.title}</h4>
                <p>作者：${a.student_name}</p>
                <p>工艺：<span class="badge craft-${a.craft}">${a.craft}</span></p>
                <p>完成日期：${a.finish_date}</p>
                <p>状态：${a.is_exhibited ? '<span class="badge status-参展">参展中</span>' : '<span class="badge status-未参展">未参展</span>'}</p>
            </div>
        </div>
    `;
}

loadPublicArtworks();
