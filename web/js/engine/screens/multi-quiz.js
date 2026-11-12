import { goToScreen } from "../router.js";
import { media } from "../media.js";
import { praise, scold } from "../voice.js";

export function renderMultiQuiz(container, data, course, meta) {
    const { eyebrow, title, lead, image, imageAlt, media: mediaData, options, feedback } = data;
    const { back, next } = course.ui;

    const m = mediaData || { type: "image", src: image, alt: imageAlt };

    let failCount = 0;
    let streak    = 0;

    container.innerHTML = `
        <section class="learning-screen">
            <div class="screen-content features-layout">

                <div class="features-media">
                    ${media(m)}
                </div>

                <div class="features-body">
                    <div class="eyebrow">${eyebrow}</div>
                    <h1>${title}</h1>
                    <p class="lead">${lead}</p>

                    <div class="features-options">
                        ${options.map((opt, i) => `
                            <label class="feature-option">
                                <input type="checkbox" value="${opt.value}" data-index="${i}">
                                <span>${opt.text}</span>
                            </label>
                        `).join("")}
                    </div>

                    <div class="quiz-feedback" id="features-feedback" aria-live="polite"></div>
                </div>
            </div>

            <div class="screen-actions">
                <button type="button" class="secondary-button" data-nav="back">${back}</button>
                <button type="button" class="primary-button"   id="features-check" disabled>Проверить</button>
                <button type="button" class="primary-button"   data-nav="next" hidden>${next}</button>
            </div>
        </section>
    `;

    const feedbackEl = container.querySelector("#features-feedback");
    const checkBtn   = container.querySelector("#features-check");
    const nextBtn    = container.querySelector('[data-nav="next"]');
    const inputs     = [...container.querySelectorAll(".feature-option input")];

    inputs.forEach(input => {
        input.addEventListener("change", () => {
            checkBtn.disabled = !inputs.some(i => i.checked);
            feedbackEl.textContent = "";
            feedbackEl.className = "quiz-feedback";
        });
    });

    checkBtn.addEventListener("click", () => {
        const selected = inputs.filter(i => i.checked).map(i => i.value);
        const correct  = options.filter(o => o.correct).map(o => o.value);

        const ok =
            selected.length === correct.length &&
            selected.every(v => correct.includes(v));

        if (ok) {
            streak += 1;
            feedbackEl.innerHTML = `<span class="icon">✓</span><span class="mentor-tag">Ингрид</span><span>${praise({ failCount, streak })}</span>`;
            feedbackEl.className = "quiz-feedback correct";
            failCount = 0;
        } else {
            failCount += 1;
            streak = 0;
            feedbackEl.innerHTML = `<span class="icon">✕</span><span class="mentor-tag">Ингрид</span><span>${scold({ failCount })}</span>`;
            feedbackEl.className = "quiz-feedback retry";
        }

        // прячем «Проверить», показываем «Дальше»
        checkBtn.hidden = true;
        nextBtn.hidden  = false;
    });

    container.querySelector('[data-nav="back"]')
        .addEventListener("click", () => goToScreen(meta.prev));

    nextBtn.addEventListener("click", () => goToScreen(meta.next));
}