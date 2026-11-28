import { goToScreen } from "../router.js";
import { media } from "../media.js";
import { praise, scold } from "../voice.js";

export function renderPairQuiz(container, data, course, meta) {
    const { eyebrow, title, lead, options, feedback } = data;
    const { back, next } = course.ui;

    let failCount = 0;
    let streak    = 0;

    container.innerHTML = `
        <section class="learning-screen">
            <div class="screen-content">
                <div class="eyebrow">${eyebrow}</div>
                <h1>${title}</h1>
                <p class="lead">${lead}</p>

                <div class="compare-layout" style="--cols:${options.length}">
                    ${options.map((opt, i) => {
                        const m = opt.media || { type: "image", src: opt.image, alt: opt.alt };
                        return `
                            <button type="button" class="compare-card" data-index="${i}">
                                <span class="compare-label">
                                    <span class="quiz-letter">${String.fromCharCode(65 + i)}</span>
                                    <span>${opt.label}</span>
                                </span>
                                ${media(m)}
                                ${opt.caption ? `<span class="compare-caption" hidden>${opt.caption}</span>` : ""}
                            </button>
                        `;
                    }).join("")}
                </div>

                <div class="quiz-feedback" id="compare-feedback" aria-live="polite"></div>
            </div>

            <div class="screen-actions">
                <button type="button" class="secondary-button" data-nav="back">${back}</button>
                <button type="button" class="primary-button"   data-nav="next" disabled>${next}</button>
            </div>
        </section>
    `;

    const feedbackEl = container.querySelector("#compare-feedback");
    const nextBtn    = container.querySelector('[data-nav="next"]');

    container.querySelectorAll(".compare-card").forEach(card => {
        card.addEventListener("click", () => {
            const idx = Number(card.dataset.index);
            const opt = options[idx];

            container.querySelectorAll(".compare-card")
                .forEach(c => c.classList.remove("selected", "correct", "wrong"));
            card.classList.add("selected");

            // показываем подписи после ответа
            container.querySelectorAll(".compare-caption")
                .forEach(c => c.removeAttribute("hidden"));

            if (opt.correct) {
                card.classList.add("correct");
                streak += 1;
                feedbackEl.innerHTML = `<span class="icon">✓</span><span class="mentor-tag">Ингрид</span><span>${praise({ failCount, streak })}</span>`;
                feedbackEl.className = "quiz-feedback correct";
                failCount = 0;
            } else {
                card.classList.add("wrong");
                container.querySelectorAll(".compare-card").forEach(c => {
                    const i = Number(c.dataset.index);
                    if (options[i].correct) c.classList.add("correct");
                });
                failCount += 1;
                streak = 0;
                feedbackEl.innerHTML = `<span class="icon">✕</span><span class="mentor-tag">Ингрид</span><span>${scold({ failCount })}</span>`;
                feedbackEl.className = "quiz-feedback retry";
            }

            nextBtn.disabled = false;
        });
    });

    container.querySelector('[data-nav="back"]')
        .addEventListener("click", () => goToScreen(meta.prev));
    nextBtn.addEventListener("click", () => goToScreen(meta.next));
}