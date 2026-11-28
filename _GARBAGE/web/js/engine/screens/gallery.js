import { goToScreen } from "../router.js";
import { media } from "../media.js";

export function renderGallery(container, data, course, meta) {
    const { eyebrow, title, lead, reflection, items, columns = 3 } = data;
    const { back, next } = course.ui;

    // считаем, сколько рядов нужно, чтобы всё уместилось
    const rows = Math.ceil(items.length / columns);

    container.innerHTML = `
        <section class="learning-screen">
            <div class="screen-content">
                <div class="eyebrow">${eyebrow}</div>
                <h1>${title}</h1>
                <p class="lead">${lead}</p>

                <div class="media-gallery" style="--cols:${columns};--rows:${rows}">
                    ${items.map(item => `
                        <figure class="media-card">
                            ${media(item.media)}
                        </figure>
                    `).join("")}
                </div>

                ${reflection ? `
                    <div class="gallery-reflection">
                        <p>${reflection}</p>
                    </div>
                ` : ""}
            </div>

            <div class="screen-actions">
                <button type="button" class="secondary-button" data-nav="back">${back}</button>
                <button type="button" class="primary-button"   data-nav="next" ${meta.next ? "" : "disabled"}>${next}</button>
            </div>
        </section>
    `;

    container.querySelector('[data-nav="back"]')
        .addEventListener("click", () => goToScreen(meta.prev));

    if (meta.next) {
        container.querySelector('[data-nav="next"]')
            .addEventListener("click", () => goToScreen(meta.next));
    }
}