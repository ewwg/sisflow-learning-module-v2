let stylesAdded = false;

export function renderCourseList(
    container,
    directions,
    getTraining,
    startTraining
) {
    renderDirections(
        container,
        directions,
        getTraining,
        startTraining
    );

    addStyles();
}

function renderDirections(
    container,
    directions,
    getTraining,
    startTraining
) {
    container.innerHTML = `
        <section class="course-list">
            <div class="course-list-header">
                <div class="course-list-eyebrow">SISFLOW</div>
                <h1>Все направления</h1>
                <p>Выбери направление для обучения.</p>
            </div>

            <div class="course-list-grid"></div>
        </section>
    `;

    const grid = container.querySelector(".course-list-grid");

    directions.forEach(direction => {
        const card = document.createElement("button");

        card.type = "button";
        card.className = "course-card";

        card.innerHTML = `
            <span class="course-card-title">
                ${direction.title}
            </span>

            <span class="course-card-description">
                ${direction.description || ""}
            </span>

            <span class="course-card-arrow">
                →
            </span>
        `;

        card.addEventListener("click", () => {
            renderTopics(
                container,
                direction,
                directions,
                getTraining,
                startTraining
            );
        });

        grid.appendChild(card);
    });
}

function renderTopics(
    container,
    group,
    rootDirections,
    getTraining,
    startTraining
) {
    container.innerHTML = `
        <section class="course-list">
            <div class="course-list-header">
                <button
                    type="button"
                    class="course-back"
                >
                    ← Назад
                </button>

                <div class="course-list-eyebrow">
                    ${group.title}
                </div>

                <h1>Выбери тему</h1>

                <p>
                    Выбери тему, которую хочешь изучать.
                </p>
            </div>

            <div class="course-list-grid"></div>
        </section>
    `;

    const backButton =
        container.querySelector(".course-back");

    backButton.addEventListener("click", () => {
        renderDirections(
            container,
            rootDirections,
            getTraining,
            startTraining
        );
    });

    const grid =
        container.querySelector(".course-list-grid");

    (group.topics || []).forEach(topic => {
        const hasChildren =
            Array.isArray(topic.topics) &&
            topic.topics.length > 0;

        const card = document.createElement("button");

        card.type = "button";
        card.className = "course-card";

        card.innerHTML = `
            <span class="course-card-title">
                ${topic.title}
            </span>

            <span class="course-card-description">
                ${topic.description || ""}
            </span>

            <span class="course-card-arrow">
                ${hasChildren ? "→" : "›"}
            </span>
        `;

        card.addEventListener("click", () => {
            if (hasChildren) {
                renderTopics(
                    container,
                    topic,
                    rootDirections,
                    getTraining,
                    startTraining
                );

                return;
            }

            const training =
                getTraining(topic.id);

            if (!training) {
                console.log(
                    `Обучение для темы "${topic.title}" пока не подключено.`
                );

                return;
            }

            startTraining(training);
        });

        grid.appendChild(card);
    });
}

function addStyles() {
    if (stylesAdded) {
        return;
    }

    stylesAdded = true;

    const style = document.createElement("style");

    style.textContent = `
        .course-list {
            max-width: 1100px;
            margin: 0 auto;
            padding: 48px 24px 80px;
            color: #292522;
        }

        .course-list-header {
            margin-bottom: 36px;
        }

        .course-list-eyebrow {
            margin-bottom: 10px;
            font-size: 12px;
            font-weight: 700;
            letter-spacing: 0.14em;
            text-transform: uppercase;
            color: #8a8179;
        }

        .course-list-header h1 {
            margin: 0 0 10px;
            font-size: 38px;
            line-height: 1.1;
            font-weight: 700;
        }

        .course-list-header p {
            margin: 0;
            max-width: 650px;
            font-size: 16px;
            line-height: 1.6;
            color: #766e68;
        }

        .course-back {
            display: inline-flex;
            align-items: center;
            min-height: 40px;
            margin-bottom: 24px;
            padding: 8px 0;
            border: 0;
            background: transparent;
            color: #6f665f;
            font: inherit;
            font-size: 14px;
            cursor: pointer;
        }

        .course-back:hover {
            color: #292522;
        }

        .course-list-grid {
            display: grid;
            grid-template-columns:
                repeat(auto-fit, minmax(240px, 1fr));
            gap: 16px;
        }

        .course-card {
            position: relative;
            display: flex;
            flex-direction: column;
            align-items: flex-start;
            min-height: 150px;
            padding: 24px;
            border: 1px solid #e5dfd9;
            border-radius: 18px;
            background: #fff;
            color: #292522;
            text-align: left;
            cursor: pointer;
            transition:
                border-color 0.15s ease,
                transform 0.15s ease,
                box-shadow 0.15s ease;
        }

        .course-card:hover {
            border-color: #cfc6bf;
            transform: translateY(-2px);
            box-shadow:
                0 8px 24px rgba(41, 37, 34, 0.07);
        }

        .course-card:focus-visible,
        .course-back:focus-visible {
            outline: 2px solid #292522;
            outline-offset: 3px;
        }

        .course-card-title {
            padding-right: 32px;
            font-size: 19px;
            line-height: 1.3;
            font-weight: 650;
        }

        .course-card-description {
            margin-top: 10px;
            padding-right: 24px;
            font-size: 14px;
            line-height: 1.5;
            color: #766e68;
        }

        .course-card-arrow {
            position: absolute;
            right: 20px;
            bottom: 20px;
            font-size: 20px;
            color: #8a8179;
        }

        @media (max-width: 640px) {
            .course-list {
                padding: 32px 16px 56px;
            }

            .course-list-header h1 {
                font-size: 30px;
            }

            .course-list-grid {
                grid-template-columns: 1fr;
            }

            .course-card {
                min-height: 130px;
            }
        }
    `;

    document.head.appendChild(style);
}

