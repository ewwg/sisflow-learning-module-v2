import { goToScreen } from "../router.js";

export function renderInfo(container, data, course, meta) {
    const { eyebrow, title, lead, heading, text, note } = data;
    const { back, next } = course.ui;

    // text может быть строкой или массивом — приводим к массиву
    const paragraphs = Array.isArray(text) ? text : (text ? [text] : []);

    container.innerHTML = `
        <section class="learning-screen">
            <div class="screen-content">
                <div class="eyebrow">${eyebrow}</div>
                <h1>${title}</h1>
                <p class="lead">${lead}</p>

                <div class="info-panel">
                    ${heading ? `<h2>${heading}</h2>` : ""}
                    ${paragraphs.map(p => `<p>${p}</p>`).join("")}
                    ${note ? `<p>${note}</p>` : ""}
                </div>
            </div>

<div class="screen-actions">

    ${
        meta.prev !== null
        ?
        `<button type="button" class="secondary-button" data-nav="back">
            ${back}
        </button>`
        :
        ""
    }


    ${
        meta.next !== null
        ?
        `<button type="button" class="primary-button" data-nav="next">
            ${next}
        </button>`
        :
        ""
    }

</div>
        </section>
    `;

const backButton =
    container.querySelector('[data-nav="back"]');

if (backButton) {

    backButton.addEventListener(
        "click",
        () => goToScreen(meta.prev)
    );

}


const nextButton =
    container.querySelector('[data-nav="next"]');

if (nextButton) {

    nextButton.addEventListener(
        "click",
        () => goToScreen(meta.next)
    );

}
}