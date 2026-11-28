import { goToScreen } from "../router.js";

export function renderStart(container, data, course, meta) {
    const { eyebrow, title, lead } = data;
    const { start } = course.ui;

    container.innerHTML = `
        <section class="learning-screen">
            <div class="screen-content">
                <div class="eyebrow">${eyebrow}</div>
                <h1>${title}</h1>
                <p class="lead">${lead}</p>
            </div>

            <div class="screen-actions">
                <div></div>
                <button type="button" class="primary-button" data-nav="next">${start}</button>
            </div>
        </section>
    `;

    container.querySelector('[data-nav="next"]')
        .addEventListener("click", () => goToScreen(meta.next));
}