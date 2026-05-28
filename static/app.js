const API_BASE = 'http://localhost:7189/api';

let currentMonth = new Date();

document.addEventListener('DOMContentLoaded', function() {
    initTabs();
    loadSeries();
    loadVideos();
    loadStats();
    loadCalendar();
    loadSeriesSelects();
});

function initTabs() {
    const navBtns = document.querySelectorAll('.nav-btn');
    navBtns.forEach(btn => {
        btn.addEventListener('click', function() {
            const tab = this.dataset.tab;
            navBtns.forEach(b => b.classList.remove('active'));
            this.classList.add('active');
            document.querySelectorAll('.tab-content').forEach(content => {
                content.classList.remove('active');
            });
            document.getElementById(tab).classList.add('active');

            if (tab === 'videos') {
                loadVideos();
            } else if (tab === 'stats') {
                loadStats();
            } else if (tab === 'calendar') {
                loadCalendar();
            }
        });
    });
}

async function loadSeries() {
    const response = await fetch(`${API_BASE}/series`);
    const series = await response.json() || [];
    const container = document.getElementById('seriesList');
    
    const categoryColors = {
        '科技': '#3b82f6',
        '生活': '#10b981',
        '教程': '#f59e0b',
        '娱乐': '#ef4444',
        '其他': '#8b5cf6'
    };

    container.innerHTML = series.map(s => `
        <div class="card">
            <div class="card-header">
                <span class="badge" style="background-color: ${categoryColors[s.category] || '#666'}">${s.category}</span>
                <div class="card-actions">
                    <button class="btn-icon" onclick="editSeries(${s.id})" title="编辑">✏️</button>
                    <button class="btn-icon" onclick="deleteSeries(${s.id})" title="删除">🗑️</button>
                </div>
            </div>
            <h3>${s.name}</h3>
            <p class="card-desc">${s.description || '暂无描述'}</p>
            <div class="card-footer">
                <span>📅 ${s.frequency}</span>
            </div>
        </div>
    `).join('');
}

async function loadSeriesSelects() {
    const response = await fetch(`${API_BASE}/series`);
    const series = await response.json() || [];
    
    const filterSelect = document.getElementById('filterSeries');
    const videoSelect = document.getElementById('videoSeries');
    
    filterSelect.innerHTML = '<option value="">全部系列</option>';
    videoSelect.innerHTML = '<option value="">请选择系列</option>';
    
    series.forEach(s => {
        filterSelect.innerHTML += `<option value="${s.id}">${s.name}</option>`;
        videoSelect.innerHTML += `<option value="${s.id}">${s.name}</option>`;
    });
}

function showSeriesModal() {
    document.getElementById('seriesModalTitle').textContent = '新建系列';
    document.getElementById('seriesForm').reset();
    document.getElementById('seriesId').value = '';
    document.getElementById('seriesModal').style.display = 'block';
}

function closeSeriesModal() {
    document.getElementById('seriesModal').style.display = 'none';
}

async function editSeries(id) {
    const response = await fetch(`${API_BASE}/series/${id}`);
    const s = await response.json();
    
    document.getElementById('seriesModalTitle').textContent = '编辑系列';
    document.getElementById('seriesId').value = s.id;
    document.getElementById('seriesName').value = s.name;
    document.getElementById('seriesCategory').value = s.category;
    document.getElementById('seriesFrequency').value = s.frequency;
    document.getElementById('seriesDescription').value = s.description || '';
    
    document.getElementById('seriesModal').style.display = 'block';
}

async function saveSeries(event) {
    event.preventDefault();
    
    const id = document.getElementById('seriesId').value;
    const data = {
        name: document.getElementById('seriesName').value,
        category: document.getElementById('seriesCategory').value,
        frequency: document.getElementById('seriesFrequency').value,
        description: document.getElementById('seriesDescription').value
    };

    const url = id ? `${API_BASE}/series/${id}` : `${API_BASE}/series`;
    const method = id ? 'PUT' : 'POST';

    await fetch(url, {
        method: method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
    });

    closeSeriesModal();
    loadSeries();
    loadSeriesSelects();
    loadStats();
}

async function deleteSeries(id) {
    if (confirm('确定要删除这个系列吗？系列下的所有视频也会被删除。')) {
        await fetch(`${API_BASE}/series/${id}`, { method: 'DELETE' });
        loadSeries();
        loadSeriesSelects();
        loadVideos();
        loadStats();
    }
}

async function loadVideos() {
    const seriesId = document.getElementById('filterSeries').value;
    const url = seriesId ? `${API_BASE}/videos?seriesId=${seriesId}` : `${API_BASE}/videos`;
    
    const response = await fetch(url);
    const videos = await response.json() || [];
    
    const container = document.getElementById('videoList');
    
    const statusColors = {
        '规划中': '#64748b',
        '拍摄中': '#f59e0b',
        '剪辑中': '#8b5cf6',
        '已发布': '#10b981'
    };

    container.innerHTML = videos.map(v => `
        <div class="video-item">
            <div class="video-info">
                <div>
                    <h4>${v.title}</h4>
                    <p class="video-meta">
                        <span class="badge" style="background-color: ${statusColors[v.status]}">${v.status}</span>
                        <span>📁 ${v.seriesName}</span>
                        <span>📅 ${v.publishDate}</span>
                    </p>
                </div>
                <div class="video-stats">
                    <span>👁️ ${formatNumber(v.views)}</span>
                    <span>👍 ${formatNumber(v.likes)}</span>
                </div>
            </div>
            <div class="video-actions">
                <button class="btn-secondary" onclick="showDataModal(${v.id}, '${v.title}', ${v.views}, ${v.likes})">📊 更新数据</button>
                <button class="btn-icon" onclick="editVideo(${v.id})" title="编辑">✏️</button>
                <button class="btn-icon" onclick="deleteVideo(${v.id})" title="删除">🗑️</button>
            </div>
        </div>
    `).join('');
}

function formatNumber(num) {
    if (num >= 10000) {
        return (num / 10000).toFixed(1) + 'w';
    }
    return num.toLocaleString();
}

function showVideoModal() {
    document.getElementById('videoModalTitle').textContent = '新建视频';
    document.getElementById('videoForm').reset();
    document.getElementById('videoId').value = '';
    document.getElementById('videoViews').value = '0';
    document.getElementById('videoLikes').value = '0';
    document.getElementById('videoPublishDate').value = new Date().toISOString().split('T')[0];
    document.getElementById('videoModal').style.display = 'block';
}

function closeVideoModal() {
    document.getElementById('videoModal').style.display = 'none';
}

async function editVideo(id) {
    const response = await fetch(`${API_BASE}/videos/${id}`);
    const v = await response.json();
    
    document.getElementById('videoModalTitle').textContent = '编辑视频';
    document.getElementById('videoId').value = v.id;
    document.getElementById('videoTitle').value = v.title;
    document.getElementById('videoSeries').value = v.seriesId;
    document.getElementById('videoPublishDate').value = v.publishDate;
    document.getElementById('videoLink').value = v.videoLink || '';
    document.getElementById('videoStatus').value = v.status;
    document.getElementById('videoViews').value = v.views;
    document.getElementById('videoLikes').value = v.likes;
    
    document.getElementById('videoModal').style.display = 'block';
}

async function saveVideo(event) {
    event.preventDefault();
    
    const id = document.getElementById('videoId').value;
    const data = {
        title: document.getElementById('videoTitle').value,
        seriesId: parseInt(document.getElementById('videoSeries').value),
        publishDate: document.getElementById('videoPublishDate').value,
        videoLink: document.getElementById('videoLink').value,
        status: document.getElementById('videoStatus').value,
        views: parseInt(document.getElementById('videoViews').value) || 0,
        likes: parseInt(document.getElementById('videoLikes').value) || 0
    };

    const url = id ? `${API_BASE}/videos/${id}` : `${API_BASE}/videos`;
    const method = id ? 'PUT' : 'POST';

    await fetch(url, {
        method: method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
    });

    closeVideoModal();
    loadVideos();
    loadStats();
    loadCalendar();
}

async function deleteVideo(id) {
    if (confirm('确定要删除这个视频吗？')) {
        await fetch(`${API_BASE}/videos/${id}`, { method: 'DELETE' });
        loadVideos();
        loadStats();
        loadCalendar();
    }
}

function showDataModal(id, title, views, likes) {
    document.getElementById('dataVideoId').value = id;
    document.getElementById('dataVideoTitle').textContent = title;
    document.getElementById('dataViews').value = views;
    document.getElementById('dataLikes').value = likes;
    document.getElementById('dataModal').style.display = 'block';
}

function closeDataModal() {
    document.getElementById('dataModal').style.display = 'none';
}

async function saveData(event) {
    event.preventDefault();
    
    const id = document.getElementById('dataVideoId').value;
    const views = parseInt(document.getElementById('dataViews').value) || 0;
    const likes = parseInt(document.getElementById('dataLikes').value) || 0;

    const response = await fetch(`${API_BASE}/videos/${id}`);
    const video = await response.json();
    
    video.views = views;
    video.likes = likes;

    await fetch(`${API_BASE}/videos/${id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(video)
    });

    closeDataModal();
    loadVideos();
    loadStats();
}

async function loadStats() {
    const response = await fetch(`${API_BASE}/stats`);
    const stats = await response.json() || [];
    
    const container = document.getElementById('statsList');
    
    container.innerHTML = stats.map((s, index) => `
        <div class="stats-item">
            <div class="stats-rank">#${index + 1}</div>
            <div class="stats-info">
                <h4>${s.seriesName}</h4>
                <p>视频总数: ${s.totalVideos}</p>
            </div>
            <div class="stats-numbers">
                <div class="stat">
                    <span class="stat-value">${formatNumber(s.totalViews)}</span>
                    <span class="stat-label">总观看</span>
                </div>
                <div class="stat">
                    <span class="stat-value">${s.averageViews !== null ? formatNumber(Math.round(s.averageViews)) : '暂无视频'}</span>
                    <span class="stat-label">平均观看</span>
                </div>
            </div>
        </div>
    `).join('');
}

function changeMonth(delta) {
    currentMonth.setMonth(currentMonth.getMonth() + delta);
    loadCalendar();
}

async function loadCalendar() {
    const year = currentMonth.getFullYear();
    const month = currentMonth.getMonth() + 1;
    
    document.getElementById('currentMonth').textContent = `${year}年${month}月`;
    
    const response = await fetch(`${API_BASE}/calendar?year=${year}&month=${month}`);
    const videos = await response.json() || [];
    
    const firstDay = new Date(year, month - 1, 1);
    const lastDay = new Date(year, month, 0);
    const startPadding = firstDay.getDay();
    
    const days = [];
    for (let i = 0; i < startPadding; i++) {
        days.push(null);
    }
    for (let i = 1; i <= lastDay.getDate(); i++) {
        days.push(i);
    }

    const weekDays = ['日', '一', '二', '三', '四', '五', '六'];
    const statusColors = {
        '规划中': '#e0e7ff',
        '拍摄中': '#fef3c7',
        '剪辑中': '#ede9fe',
        '已发布': '#d1fae5'
    };
    
    let html = '<div class="calendar-weekdays">';
    weekDays.forEach(day => {
        html += `<div class="calendar-weekday">${day}</div>`;
    });
    html += '</div>';
    
    html += '<div class="calendar-days">';
    days.forEach(day => {
        if (day === null) {
            html += '<div class="calendar-day empty"></div>';
        } else {
            const dateStr = `${year}-${String(month).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
            const dayVideos = videos.filter(v => v.publishDate === dateStr);
            const isToday = new Date().toISOString().split('T')[0] === dateStr;
            
            html += `<div class="calendar-day ${isToday ? 'today' : ''}">
                <div class="day-number">${day}</div>
                <div class="day-events">`;
            
            dayVideos.forEach(v => {
                html += `<div class="event" style="background-color: ${statusColors[v.status]}" title="${v.title}\n${v.seriesName}\n${v.status}">
                    ${v.title.length > 8 ? v.title.substring(0, 8) + '...' : v.title}
                </div>`;
            });
            
            html += '</div></div>';
        }
    });
    html += '</div>';
    
    document.getElementById('calendarGrid').innerHTML = html;
}

window.onclick = function(event) {
    if (event.target.classList.contains('modal')) {
        event.target.style.display = 'none';
    }
}
