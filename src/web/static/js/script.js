/**
 * Groupie Tracker - Main Frontend Logic
 */

// 1. Slider Module
const SliderManager = {
    initAll() {
        const configs = [
            { id: 'creation-slider', display: 'creation-display', minIn: 'input-creation-min', maxIn: 'input-creation-max' },
            { id: 'album-slider', display: 'album-display', minIn: 'input-album-min', maxIn: 'input-album-max' }
        ];
        configs.forEach(cfg => this.setup(cfg));
    },

    setup(cfg) {
        const container = document.getElementById(cfg.id);
        if (!container) return;

        const el = {
            min: container.querySelector('.range-min'),
            max: container.querySelector('.range-max'),
            track: container.querySelector('.range-track'),
            display: document.getElementById(cfg.display),
            inputMin: document.getElementById(cfg.minIn),
            inputMax: document.getElementById(cfg.maxIn)
        };

        const update = () => {
            let v1 = parseInt(el.min.value), v2 = parseInt(el.max.value);
            if (v1 > v2) [v1, v2] = [v2, v1];

            const minLimit = parseInt(el.min.min), maxLimit = parseInt(el.min.max);
            const p1 = ((v1 - minLimit) / (maxLimit - minLimit)) * 100;
            const p2 = ((v2 - minLimit) / (maxLimit - minLimit)) * 100;

            el.track.style.left = p1 + "%";
            el.track.style.right = (100 - p2) + "%";

            el.display.innerText = `${v1} — ${v2}`;
            el.inputMin.value = v1;
            el.inputMax.value = v2;
        };

        el.min.oninput = update;
        el.max.oninput = update;
        update();
    }
};

// 2. Search Module
const SearchManager = {
    input: document.getElementById('search-input'),
    results: document.getElementById('search-results'),
    activeIndex: -1,
    timeout: null,

    init() {
        if (!this.input) return;

        this.input.addEventListener('input', (e) => this.handleInput(e.target.value));
        this.input.addEventListener('keydown', (e) => this.handleNavigation(e));

        document.addEventListener('click', (e) => {
            if (!e.target.closest('.search-container')) this.hide();
        });
    },

    handleInput(query) {
        clearTimeout(this.timeout);
        const term = query.trim();

        if (!term) return this.hide();

        this.timeout = setTimeout(async () => {
            try {
                const res = await fetch(`/api/search?q=${encodeURIComponent(term)}`);
                const data = await res.json();
                this.render(data);
            } catch (err) {
                console.error("Search failed:", err);
            }
        }, 300);
    },

    render(data) {
        if (!data?.length) return this.hide();

        this.results.innerHTML = data.map((item, i) => {
            const displayName = item.value;
            const category = item.type;
            const id = item.id;

            const bandContext = (category !== 'Band' && item.bandName)
                ? ` <span class="context-text">— ${item.bandName}</span>`
                : '';

            return `
                <div class="search-item" id="result-${i}" role="option" 
                    onclick="window.location.href='/band?id=${id}'">
                    <div class="search-info">
                        <div class="search-text">${this.highlight(displayName)}${bandContext}</div>
                        <div class="search-type">${category}</div>
                    </div>
                </div>
            `;
        }).join('');

        this.results.style.display = 'block';
        this.input.setAttribute('aria-expanded', 'true');
    },

    highlight(text) {
        const query = this.input.value.trim();
        if (!query) return text;
        const rel = new RegExp(`(${query})`, 'gi');
        return text.replace(rel, '<strong>$1</strong>');
    },

    handleNavigation(e) {
        const items = this.results.querySelectorAll('.search-item');
        if (!items.length) return;

        if (e.key === 'ArrowDown') this.move(1, items);
        else if (e.key === 'ArrowUp') this.move(-1, items);
        else if (e.key === 'Enter' && this.activeIndex > -1) items[this.activeIndex].click();
        else if (e.key === 'Escape') this.hide();
    },

    move(step, items) {
        this.activeIndex = (this.activeIndex + step + items.length) % items.length;
        items.forEach((item, i) => {
            const isActive = i === this.activeIndex;
            item.classList.toggle('active-item', isActive);
            if (isActive) item.scrollIntoView({ block: 'nearest' });
        });
    },

    hide() {
        if (!this.results) return;
        this.results.style.display = 'none';
        this.input.setAttribute('aria-expanded', 'false');
        this.activeIndex = -1;
    }
};

// 3. UI Interactions (Filters)
const UIManager = {
    init() {
        const btn = document.getElementById('toggleFilters');
        const section = document.getElementById('filterSection');
        if (btn && section) {
            btn.onclick = () => section.classList.toggle('collapsed');
        }
    }
};

document.addEventListener('DOMContentLoaded', () => {
    SliderManager.initAll();
    SearchManager.init();
    UIManager.init();
});