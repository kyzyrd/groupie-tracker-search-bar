/**
 * Groupie Tracker - Main Frontend Logic
 */

// 1. Dual Range Slider Module
const SliderManager = {
    init(containerId, options) {
        const container = document.getElementById(containerId);
        if (!container) return;

        const el = {
            min: container.querySelector('.range-min'),
            max: container.querySelector('.range-max'),
            track: container.querySelector('.range-track') || container.querySelector('.slider-track'),
            display: document.getElementById(options.displayId),
            inputMin: document.getElementById(options.inputMinId),
            inputMax: document.getElementById(options.inputMaxId)
        };

        const update = () => {
            let v1 = parseInt(el.min.value);
            let v2 = parseInt(el.max.value);

            if (v1 > v2) [el.min.value, el.max.value] = [v2, v1];

            const minLimit = parseInt(el.min.min);
            const maxLimit = parseInt(el.min.max);
            const p1 = ((v1 - minLimit) / (maxLimit - minLimit)) * 100;
            const p2 = ((v2 - minLimit) / (maxLimit - minLimit)) * 100;

            el.track.style.background = `linear-gradient(to right, #444 ${p1}%, #eb7134 ${p1}%, #eb7134 ${p2}%, #444 ${p2}%)`;
            el.display.textContent = `${v1} - ${v2}`;
            el.inputMin.value = v1;
            el.inputMax.value = v2;
        };

        el.min.oninput = update;
        el.max.oninput = update;
        update();
    }
};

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

            return `
                <div class="search-item" id="result-${i}" role="option" 
                    onclick="window.location.href='/band?id=${id}'">
                    <div class="search-info">
                        <div class="search-text">${this.highlight(displayName)}</div>
                        <div class="search-type">${category}</div>
                    </div>
                </div>
            `;
        }).join('');

        this.results.style.display = 'block';
    },

    highlight(text) {
        const query = this.input.value.trim();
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
        this.results.style.display = 'none';
        this.input.setAttribute('aria-expanded', 'false');
        this.activeIndex = -1;
    }
};

// 3. UI Interactions (Filters)
const UIManager = {
    init() {
        const toggleBtn = document.getElementById('toggleFilters');
        const filterSection = document.getElementById('filterSection');

        if (toggleBtn && filterSection) {
            toggleBtn.onclick = () => {
                filterSection.classList.toggle('collapsed');
                toggleBtn.classList.toggle('active');
            };
        }
    }
};

// Global Bootstrapper
document.addEventListener('DOMContentLoaded', () => {
    SliderManager.init('creation-slider', {
        displayId: 'creation-display',
        inputMinId: 'input-creation-min',
        inputMaxId: 'input-creation-max'
    });
    
    SliderManager.init('album-slider', {
        displayId: 'album-display',
        inputMinId: 'input-album-min',
        inputMaxId: 'input-album-max'
    });

    SearchManager.init();
    UIManager.init();
});