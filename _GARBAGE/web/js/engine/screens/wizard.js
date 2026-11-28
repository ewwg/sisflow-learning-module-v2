import { goToScreen } from "../router.js";
import { media } from "../media.js";
import { praise, scold, wizardEnd } from "../voice.js";

export function renderWizard(container, data, course, meta) {
    const {
        eyebrow, title, lead, questions,
        summaryText, summaryNext = "Дальше →",
    } = data;
    const { back, next } = course.ui;

    let index = 0;
    const results = {};

    let failCount = 0;
    let streak    = 0;

    function renderQuestion() {
        const q = questions[index];
        const isLast = index === questions.length - 1;
        const m = q.media || { type: "image", src: q.image, alt: q.alt };

        container.innerHTML = `
            <section class="learning-screen">
                <div class="screen-content quiz-layout">

                    <div class="quiz-media">
                        ${media(m)}
                    </div>

                    <div class="quiz-body">
                        <div class="eyebrow">${eyebrow} · ${index + 1}/${questions.length}</div>

                        ${index === 0 ? `
                            <h1>${title}</h1>
                            <p class="lead">${lead}</p>
                        ` : ""}

                        <h2>${q.prompt}</h2>

                        <div class="quiz-options">
                            ${q.options.map((opt, i) => `
                                <button type="button" class="quiz-option" data-index="${i}">
                                    <span class="quiz-letter">${String.fromCharCode(65 + i)}</span>
                                    <span class="quiz-text">${opt.text}</span>
                                </button>
                            `).join("")}
                        </div>

                        <div class="quiz-feedback" id="wiz-feedback" aria-live="polite"></div>
                    </div>
                </div>

                <div class="screen-actions">
                    <button type="button" class="secondary-button" data-nav="back">${back}</button>
                    <button type="button" class="primary-button"   data-nav="next" disabled>
                        ${isLast ? "Смотреть итог" : next}
                    </button>
                </div>
            </section>
        `;

        const feedbackEl = container.querySelector("#wiz-feedback");
        const nextBtn    = container.querySelector('[data-nav="next"]');

        container.querySelectorAll(".quiz-option").forEach(btn => {
            btn.addEventListener("click", () => {
                const i   = Number(btn.dataset.index);
                const opt = q.options[i];

                container.querySelectorAll(".quiz-option")
                    .forEach(b => b.classList.remove("selected", "correct", "wrong"));
                btn.classList.add("selected");

                results[q.id || index] = !!opt.correct;

                if (opt.correct) {
                    btn.classList.add("correct");
                    streak += 1;
                    feedbackEl.innerHTML = `<span class="icon">✓</span><span class="mentor-tag">Ингрид</span><span>${praise({ failCount, streak })}</span>`;
                    feedbackEl.className = "quiz-feedback correct";
                    failCount = 0;
                } else {
                    btn.classList.add("wrong");
                    container.querySelectorAll(".quiz-option").forEach(b => {
                        const j = Number(b.dataset.index);
                        if (q.options[j].correct) b.classList.add("correct");
                    });
                    failCount += 1;
                    streak = 0;
                    feedbackEl.innerHTML = `<span class="icon">✕</span><span class="mentor-tag">Ингрид</span><span>${scold({ failCount })}</span>`;
                    feedbackEl.className = "quiz-feedback retry";
                }

                nextBtn.disabled = false;
            });
        });

        nextBtn.addEventListener("click", () => {
            if (isLast) renderSummary();
            else { index += 1; renderQuestion(); }
        });

        container.querySelector('[data-nav="back"]')
            .addEventListener("click", () => {
                if (index > 0) { index -= 1; renderQuestion(); }
                else if (meta.prev) goToScreen(meta.prev);
            });
    }

    function renderSummary() {
        const total = questions.length;
        const ok = Object.values(results).filter(Boolean).length;

        container.innerHTML = `
            <section class="learning-screen">
                <div class="screen-content">
                    <div class="eyebrow">ИТОГ</div>

                    <h1>${ok} / ${total}</h1>

                    <p class="lead">${wizardEnd({ score: ok, total })}</p>
                </div>

                <div class="screen-actions">
                    <button type="button" class="secondary-button" data-nav="back">${back}</button>
                    <button type="button" class="primary-button"   data-nav="next">${summaryNext}</button>
                </div>
            </section>
        `;

        container.querySelector('[data-nav="back"]')
            .addEventListener("click", () => {
                index = questions.length - 1;
                renderQuestion();
            });

        container.querySelector('[data-nav="next"]')
            .addEventListener("click", () => goToScreen(meta.next));
    }

    renderQuestion();
}