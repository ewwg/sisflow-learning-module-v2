import { goToScreen } from "../router.js";

export function renderCards(container, data, course, meta) {
    const { eyebrow, title, lead, items } = data;
    const { back, next } = course.ui;

    container.innerHTML = `
        <section class="learning-screen">
            <div class="screen-content">
                <div class="eyebrow">${eyebrow}</div>
                <h1>${title}</h1>
                <p class="lead">${lead}</p>

                <div class="category-grid">
                    ${items.map(item => `
                        <article class="category-card">
                            <img src="${item.image}" alt="${item.alt || ""}" loading="lazy">
                            <div class="category-body">
                                <h2>${item.title}</h2>
                                <p>${item.text}</p>
                            </div>
                        </article>
                    `).join("")}
                </div>
            </div>

            <div class="screen-actions">
                <button type="button" class="secondary-button" data-nav="back">${back}</button>
                <button type="button" class="primary-button"   data-nav="next">${next}</button>
            </div>
        </section>
    `;

    container.querySelector('[data-nav="back"]')
        .addEventListener("click", () => goToScreen(meta.prev));
    container.querySelector('[data-nav="next"]')
        .addEventListener("click", () => goToScreen(meta.next));
}