import { goToScreen } from "../router.js";
import { media } from "../media.js";
import { praise, scold } from "../voice.js";

export function renderMediaQuiz(container, data, course, meta) {
    const { eyebrow, title, lead, image, imageAlt, media: mediaData, question, options, feedback } = data;
    const { back, next } = course.ui;

    const m = mediaData || { type: "image", src: image, alt: imageAlt };

    let failCount = 0;
    let streak    = 0;

    container.innerHTML = `
        <section class="learning-screen">
            <div class="screen-content quiz-layout">

                <div class="quiz-media">
                    ${media(m)}
                </div>

                <div class="quiz-body">
                    <div class="eyebrow">${eyebrow}</div>
                    <h1>${title}</h1>
                    <p class="lead">${lead}</p>

                    <h2>${question}</h2>

                    <div class="quiz-options">
                        ${options.map((opt, i) => `
                            <button type="button" class="quiz-option" data-index="${i}">
                                <span class="quiz-letter">${String.fromCharCode(65 + i)}</span>
                                <span class="quiz-text">${opt.text}</span>
                            </button>
                        `).join("")}
                    </div>

                    <div class="quiz-feedback" id="quiz-feedback" aria-live="polite"></div>
                </div>
            </div>

            <div class="screen-actions">
                <button type="button" class="secondary-button" data-nav="back">${back}</button>
                <button type="button" class="primary-button"   data-nav="next" disabled>${next}</button>
            </div>
        </section>
    `;

    const feedbackEl = container.querySelector("#quiz-feedback");
    const nextBtn    = container.querySelector('[data-nav="next"]');

    container.querySelectorAll(".quiz-option").forEach(btn => {
        btn.addEventListener("click", () => {
            const idx = Number(btn.dataset.index);
            const opt = options[idx];

            container.querySelectorAll(".quiz-option")
                .forEach(b => b.classList.remove("selected", "correct", "wrong"));
            btn.classList.add("selected");

            if (opt.correct) {
                btn.classList.add("correct");
                streak += 1;
                feedbackEl.innerHTML = `<span class="icon">✓</span><span class="mentor-tag">Ингрид</span><span>${praise({ failCount, streak })}</span>`;
                feedbackEl.className = "quiz-feedback correct";
                failCount = 0;
            } else {
                btn.classList.add("wrong");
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