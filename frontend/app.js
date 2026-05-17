/**
 * MAX Web App Chatbot - Frontend SPA
 */

const API_BASE_URL = "/api";

// --- Auth ---
const getInitData = () => {
    const urlParams = new URLSearchParams(window.location.search);
    let initData = urlParams.get('maxWebAppData') || urlParams.get('tgWebAppData');
    if (!initData) {
        initData = "query_id=mock123&user=%7B%22id%22%3A12345%2C%22username%22%3A%22tester%22%7D&hash=mockhash";
    }
    return initData;
};

const INIT_DATA = getInitData();

// --- API Client ---
const api = {
    async fetch(endpoint, options = {}) {
        const url = `${API_BASE_URL}${endpoint}`;
        const headers = {
            'Content-Type': 'application/json',
            'Authorization': `WebAppData ${INIT_DATA}`,
            'ngrok-skip-browser-warning': 'true',
            ...options.headers
        };
        const response = await fetch(url, { ...options, headers });
        if (!response.ok) throw new Error(`API ${response.status}`);
        return response.json();
    }
};

// --- State ---
const state = {
    currentView: 'gallery',
    exhibits: [],
    quests: [],
    activeQuest: null,
    activeQuestions: [],
    currentQuestionIndex: 0
};

// --- Placeholder images for exhibits without photos ---
const PLACEHOLDER_COLORS = [
    'linear-gradient(135deg, #1a237e 0%, #0d47a1 100%)',
    'linear-gradient(135deg, #1b5e20 0%, #2e7d32 100%)',
    'linear-gradient(135deg, #4a148c 0%, #6a1b9a 100%)',
    'linear-gradient(135deg, #b71c1c 0%, #c62828 100%)',
    'linear-gradient(135deg, #e65100 0%, #ef6c00 100%)',
    'linear-gradient(135deg, #006064 0%, #00838f 100%)',
];

function getPlaceholderBg(id) {
    return PLACEHOLDER_COLORS[id % PLACEHOLDER_COLORS.length];
}

// --- Quest HTML Template ---
const QUEST_ACTIVE_TEMPLATE = `
    <div id="quest-progress" class="quest-progress-text">Question 1 of X</div>
    <div class="question-card">
        <h2 id="question-text" class="question-text">Loading...</h2>
    </div>
    <div id="question-options" class="question-options"></div>
`;

// --- App ---
const app = {
    init() {
        this.cacheDOM();
        this.bindEvents();
        this.switchView('gallery');
    },

    cacheDOM() {
        this.views = {
            gallery: document.getElementById('view-gallery'),
            quests: document.getElementById('view-quests'),
            'quest-active': document.getElementById('view-quest-active'),
            detail: document.getElementById('view-detail')
        };
        this.nav = {
            gallery: document.getElementById('nav-gallery'),
            quests: document.getElementById('nav-quests')
        };
        this.title = document.getElementById('app-title');
        this.btnBack = document.getElementById('btn-back');
    },

    bindEvents() {
        this.btnBack.addEventListener('click', () => {
            if (state.currentView === 'detail') this.switchView('gallery');
            if (state.currentView === 'quest-active') this.switchView('quests');
        });
    },

    switchView(viewName, params = {}) {
        state.currentView = viewName;

        // Hide all views
        Object.values(this.views).forEach(v => {
            if (v) {
                v.classList.add('hidden');
                v.classList.remove('fade-enter');
            }
        });

        // Reset nav
        Object.values(this.nav).forEach(n => { if (n) n.classList.remove('active'); });

        // Show target view
        const target = this.views[viewName];
        if (target) {
            target.classList.remove('hidden');
            void target.offsetWidth;
            target.classList.add('fade-enter');
        }

        this.btnBack.classList.add('hidden');

        switch (viewName) {
            case 'gallery':
                this.title.textContent = "Exhibits";
                this.nav.gallery.classList.add('active');
                this.loadExhibits();
                break;
            case 'quests':
                this.title.textContent = "Quests";
                this.nav.quests.classList.add('active');
                this.loadQuests();
                break;
            case 'detail':
                this.btnBack.classList.remove('hidden');
                this.title.textContent = "Details";
                this.renderDetail(params.exhibit);
                break;
            case 'quest-active':
                this.btnBack.classList.remove('hidden');
                this.title.textContent = state.activeQuest ? state.activeQuest.title : "Quest";
                this.views['quest-active'].innerHTML = QUEST_ACTIVE_TEMPLATE;
                this.renderQuestion();
                break;
        }
    },

    // --- Gallery ---
    async loadExhibits() {
        try {
            const data = await api.fetch('/exhibits');
            state.exhibits = data || [];
            this.renderExhibits();
        } catch (e) {
            this.views.gallery.innerHTML = '<div class="state-message error">Failed to load exhibits</div>';
        }
    },

    renderExhibits() {
        if (state.exhibits.length === 0) {
            this.views.gallery.innerHTML = '<div class="state-message">No exhibits found</div>';
            return;
        }

        this.views.gallery.innerHTML = state.exhibits.map(ex => {
            const bg = getPlaceholderBg(ex.id);

            const imgHtml = ex.image_url
                ? `<img src="${ex.image_url}" class="exhibit-card-img" alt="${ex.title}" loading="lazy"
                       onerror="this.style.display='none'"
                       referrerpolicy="no-referrer">`
                : '';

            return `
                <div class="exhibit-card" onclick="app.switchView('detail', {exhibit: ${ex.id}})">
                    <div class="exhibit-card-img-wrap" style="background:${bg}; position:relative;">
                        ${imgHtml}
                    </div>
                    <div class="exhibit-card-body">
                        <div class="exhibit-card-title">${ex.title}</div>
                        <div class="exhibit-card-location">${ex.location || ''}</div>
                    </div>
                </div>
            `;
        }).join('');
    },

    // --- Detail ---
    renderDetail(id) {
        const ex = state.exhibits.find(e => e.id === id);
        if (!ex) return;

        document.getElementById('detail-title').textContent = ex.title;
        document.getElementById('detail-location').textContent = ex.location || 'Unknown';
        document.getElementById('detail-description').textContent = ex.description;

        const img = document.getElementById('detail-image');
        if (ex.image_url) {
            img.src = ex.image_url;
            img.setAttribute('referrerpolicy', 'no-referrer');
            img.style.display = 'block';
            img.onerror = function () { this.style.display = 'none'; };
        } else {
            img.style.display = 'none';
        }
    },

    // --- Quests ---
    async loadQuests() {
        try {
            this.views.quests.innerHTML = '<div class="state-message">Loading quests...</div>';
            const data = await api.fetch('/quests');
            state.quests = data || [];

            if (state.quests.length === 0) {
                this.views.quests.innerHTML = '<div class="state-message">No quests available yet</div>';
                return;
            }

            this.views.quests.innerHTML = state.quests.map(q => `
                <div class="quest-card">
                    <div class="quest-card-header">
                        <div class="quest-card-title">${q.title}</div>
                        <div class="quest-card-points">&#9733; ${q.reward_points}</div>
                    </div>
                    <div class="quest-card-desc">${q.description || ''}</div>
                    <button onclick="app.startQuest(${q.id})" class="btn-gold">
                        Start quest &rarr;
                    </button>
                </div>
            `).join('');

        } catch (e) {
            this.views.quests.innerHTML = '<div class="state-message error">Failed to load quests</div>';
        }
    },

    async startQuest(questId) {
        try {
            state.activeQuest = state.quests.find(q => q.id === questId);
            const questions = await api.fetch(`/quests/${questId}`);

            if (!questions || questions.length === 0) {
                alert("This quest has no questions yet!");
                return;
            }

            state.activeQuestions = questions;
            state.currentQuestionIndex = 0;
            this.switchView('quest-active');
        } catch (e) {
            console.error('Quest start error:', e);
            alert("Failed to load quest");
        }
    },

    renderQuestion() {
        const q = state.activeQuestions[state.currentQuestionIndex];

        if (!q) {
            this.views['quest-active'].innerHTML = `
                <div class="quest-finish">
                    <div class="quest-finish-icon">&#127942;</div>
                    <div class="quest-finish-title">Quest complete!</div>
                    <div class="quest-finish-sub">You answered all the questions.</div>
                    <button onclick="app.switchView('gallery')" class="btn-gold">Back to gallery</button>
                </div>
            `;
            return;
        }

        const total = state.activeQuestions.length;
        const progressEl = document.getElementById('quest-progress');
        const textEl = document.getElementById('question-text');
        const optionsEl = document.getElementById('question-options');

        if (!progressEl || !textEl || !optionsEl) {
            console.error('Quest DOM elements not found, restoring template');
            this.views['quest-active'].innerHTML = QUEST_ACTIVE_TEMPLATE;
            setTimeout(() => this.renderQuestion(), 50);
            return;
        }

        progressEl.textContent = `Question ${state.currentQuestionIndex + 1} of ${total}`;
        textEl.textContent = q.text;

        let options = [];
        try {
            options = typeof q.options === 'string' ? JSON.parse(q.options) : q.options;
        } catch (e) { console.error('Options parse error:', e); }

        optionsEl.innerHTML = options.map(opt => `
            <button onclick="app.submitAnswer('${opt.replace(/'/g, "\\'")}', this)" class="option-btn">
                ${opt}
            </button>
        `).join('');
    },

    async submitAnswer(answer, btnElement) {
        const q = state.activeQuestions[state.currentQuestionIndex];
        const questId = state.activeQuest.id;

        const allBtns = document.getElementById('question-options').querySelectorAll('button');
        allBtns.forEach(b => b.disabled = true);

        try {
            const res = await api.fetch(`/quests/${questId}/questions/${q.id}/answer`, {
                method: 'POST',
                body: JSON.stringify({ answer: answer })
            });

            btnElement.classList.add(res.correct ? 'anim-correct' : 'anim-incorrect');
        } catch (e) {
            btnElement.classList.add('anim-incorrect');
        }

        setTimeout(() => {
            state.currentQuestionIndex++;
            this.renderQuestion();
        }, 1000);
    }
};

document.addEventListener('DOMContentLoaded', () => app.init());
