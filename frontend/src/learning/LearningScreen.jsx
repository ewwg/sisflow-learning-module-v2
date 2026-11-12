import React, { useEffect, useRef, useState } from "react";
import { useParams, useSearchParams } from "react-router-dom";


import ElementRenderer from "./ElementRenderer";
import FeedbackBanner from "./FeedbackBanner";
import { useLearning } from "../appshell/LearningContext";
import { startActivitySession, flushActivityTelemetry, setTelemetryContext, trackActivityEvent } from "../lib/telemetry";
import "./styles/index.css";


export default function LearningScreen() {
    const { id } = useParams();
  
    const [searchParams, setSearchParams] = useSearchParams();
    const currentUnitId = useRef(null);
    const jumpProcessed = useRef(null);   // ← добавить
    // Set before child exercise effects run: all component events are scoped to
    // the currently opened course, not merely to the longer-lived activity tab.
    setTelemetryContext({ course_id: id || null });

    const {
        setUnit: setGlobalUnit,
        setCourseID,
        setHeaderOverride,
    } = useLearning();

    const [screen, setScreen] = useState(null);
    const [evaluation, setEvaluation] = useState(null);
    const [behavior, setBehavior] = useState(null);
    const [feedback, setFeedback] = useState(null);
    const [attempts, setAttempts] = useState(0);
    const [assessment, setAssessment] = useState({ operations: [], totalAttempts: 0, totalCorrect: 0 });
    const [progress, setProgress] = useState({ units: [], completed: 0, skipped: 0, incomplete: 0, incorrect: 0, total: 0 });
    const [unit, setUnit] = useState(null);
    const [state, setState] = useState("active");
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState(null);
    const [courseTree, setCourseTree] = useState(null);
    const [courseTreeLoaded, setCourseTreeLoaded] = useState(false);
    const trackedCourseRef = useRef(null);
    const trackedLearningLocationRef = useRef(null);

    const initialLoadDone = useRef(false);
    const targetUnit = searchParams.get("unit");

    function applyResponse(data) {
        setScreen(data.screen ?? null);
        setEvaluation(data.evaluation ?? null);
        setBehavior(data.behavior ?? null);
        setFeedback(data.feedback ?? null);
        setAttempts(data.attempts ?? 0);
        setAssessment(data.assessment ?? { operations: [], totalAttempts: 0, totalCorrect: 0 });
        setProgress(data.progress ?? { units: [], completed: 0, skipped: 0, incomplete: 0, incorrect: 0, total: 0 });
        setUnit(data.unit ?? null);
        setState(data.state ?? "active");

        if (data.unit?.id && id) {
            localStorage.setItem(`sisflow_last_unit_${id}`, data.unit.id);
            currentUnitId.current = data.unit.id;
        }
    }

    // Общая телеметрия учебной навигации. События привязаны к activity-сессии,
    // а не к legacy learning session, используемой runtime для ответов.
    useEffect(() => {
        if (!id || trackedCourseRef.current === id) return;
        trackedCourseRef.current = id;
        trackedLearningLocationRef.current = null;
        trackActivityEvent("course_opened", {
            course_id: id,
            source: "learning_player",
            context: { course_id: id },
        });
    }, [id]);

    useEffect(() => {
        if (!id || !unit?.id || !screen?.id || !courseTreeLoaded) return;
        const locationKey = `${id}:${unit.id}:${screen.id}`;
        if (trackedLearningLocationRef.current === locationKey) return;
        trackedLearningLocationRef.current = locationKey;

        const treeUnit = courseTree?.units?.find((item) => item.id === unit.id) || {};
        const unitType = treeUnit.type || "unknown";
        const unitTitle = treeUnit.title || unit.title || unit.id;
        const common = {
            course_id: id,
            unit_id: unit.id,
            unit_type: unitType,
            unit_title: unitTitle,
            unit_index: unit.index ?? null,
            unit_total: unit.total ?? null,
            screen_id: screen.id,
            context: { course_id: id, unit_id: unit.id, screen_id: screen.id },
        };

        trackActivityEvent("learning_step_opened", common);
        if (unitType === "topic") trackActivityEvent("topic_opened", common);
        else if (unitType === "lesson") trackActivityEvent("lesson_opened", common);
        else if (unitType === "exercise") trackActivityEvent("learning_exercise_opened", common);
        else if (unitType === "module") trackActivityEvent("module_opened", common);

        const materials = Array.isArray(screen.materials) ? screen.materials : [];
        materials.forEach((material, index) => {
            trackActivityEvent("learning_material_opened", {
                ...common,
                material_id: material.id || null,
                material_type: material.type || null,
                material_title: material.title || null,
                material_asset: material.asset || null,
                material_index: index,
                context: { course_id: id, unit_id: unit.id, screen_id: screen.id, material_id: material.id || null },
            });
        });
    }, [id, unit, screen, courseTree, courseTreeLoaded]);

    // ─── 1. Загрузка / jump ──────────────────────────────────
    useEffect(() => {
        let cancelled = false;
        if (!id) return;

        // Если уже там — не прыгаем
        if (targetUnit && currentUnitId.current === targetUnit) return;
        if (targetUnit && jumpProcessed.current === targetUnit) return;

        setLoading(true);
        setError(null);

        const promise = startActivitySession().then((activitySessionId) => targetUnit
            ? fetch(`/api/v1/learning/${encodeURIComponent(id)}`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    "X-Session-Id": activitySessionId,
                },
                body: JSON.stringify({
                    action: "jump",
                    elementId: "",
                    answer: targetUnit,
                }),
            })
            : fetch(`/api/v1/learning/${encodeURIComponent(id)}`, {
                headers: { "X-Session-Id": activitySessionId },
            }));

        promise
            .then((r) => (r.ok ? r.json() : Promise.reject(new Error(`HTTP ${r.status}`))))
            .then((data) => {
                if (cancelled) return;
                applyResponse(data);
            })
            .catch((err) => {
                if (!cancelled) setError(err.message || "Не удалось загрузить урок");
            })
            .finally(() => {
                if (!cancelled) {
                    setLoading(false);
                    initialLoadDone.current = true;
                }
            });

        return () => {
            cancelled = true;
        };
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [id, targetUnit]);

    // ─── 2. Header override ──────────────────────────────────
    useEffect(() => {
        let cancelled = false;
        if (!id) return;
        setCourseID(id);
        setHeaderOverride(null);

        setCourseTreeLoaded(false);
        fetch(`/api/v1/course-tree/${encodeURIComponent(id)}`)
            .then((r) => (r.ok ? r.json() : null))
            .then((tree) => {
                if (cancelled) return;
                setCourseTree(tree);
                setCourseTreeLoaded(true);
                setHeaderOverride({ title: tree?.title || id, badge: id });
            })
            .catch(() => {
                if (cancelled) return;
                setCourseTree(null);
                setCourseTreeLoaded(true);
                setHeaderOverride({ title: id, badge: id });
            });

        return () => { cancelled = true; };
    }, [id, setCourseID, setHeaderOverride]);

    // ─── 3. Прокидываем unit в контекст ──────────────────────
    useEffect(() => {
        if (unit) setGlobalUnit(unit);
    }, [unit, setGlobalUnit]);

    // ─── 4. Сброс при размонтировании ────────────────────────
    useEffect(() => {
        return () => {
            setGlobalUnit(null);
            setCourseID(null);
            setHeaderOverride(null);
        };
    }, [setGlobalUnit, setCourseID, setHeaderOverride]);

    async function handleAction(action, input = {}) {
        setError(null);
        try {
            const activitySessionId = await startActivitySession();
            await flushActivityTelemetry();
            const response = await fetch(
                `/api/v1/learning/${encodeURIComponent(id)}`,
                {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json",
                        "X-Session-Id": activitySessionId,
                    },
                    body: JSON.stringify({
                        action,
                        clientRequestId: input.clientRequestId || (globalThis.crypto?.randomUUID?.() ?? `req-${Date.now()}-${Math.random().toString(16).slice(2)}`),
                        clientAttemptId: input.clientAttemptId,
                        elementId: input.elementId,
                        optionId: input.optionId,
                        answer: input.answer,
                    }),
                }
            );
            if (!response.ok) throw new Error(`HTTP ${response.status}`);
            const data = await response.json();
            applyResponse(data);
            if (data.unit?.id) {
                jumpProcessed.current = data.unit.id;
            }
            // Синхронизируем URL с текущим unit
            if (data.unit?.id) {
                const current = searchParams.get("unit");
                if (current !== data.unit.id) {
                    const next = new URLSearchParams(searchParams);
                    next.set("unit", data.unit.id);
                    setSearchParams(next, { replace: true });
                }
            }
            return true;
        } catch (err) {
            setError(err.message || "Не удалось выполнить действие");
            return false;
        }
    }

    if (loading) {
        return <div className="learning-page__loading">Загрузка…</div>;
    }

    if (error) {
        return (
            <div className="learning-page">
                <div className="learning-page__error" role="alert">{error}</div>
            </div>
        );
    }

    if (state === "finished") {
        return (
            <div className="learning-page">
                <div className="learning-finished">
                    <div className="learning-finished__mark">✓</div>
                    <h1>Курс завершён</h1>
                    <p>Ты прошёл все задания курса.</p>
                    <LearningReportPanel courseId={id} />
                    <button
                        type="button"
                        className="learning-button learning-button--primary"
                        onClick={() => handleAction("reset")}
                    >
                        Пройти заново
                    </button>
                </div>
            </div>
        );
    }

    if (!screen) {
        return (
            <div className="learning-page">
                <div className="learning-page__error">Экран отсутствует.</div>
            </div>
        );
    }

    const layout = screen.layout ?? {};
    const elements = Array.isArray(screen.elements) ? screen.elements : [];
    const telemetryContext = {
        course_id: id || null,
        unit_id: unit?.id ?? null,
        exercise_id: unit?.exerciseId ?? null,
        content_id: unit?.contentId ?? null,
        screen_id: screen?.id ?? unit?.screenId ?? null,
    };

    return (
        <div className="learning-page">
            {unit && unit.total > 0 && <ProgressBar unit={unit} />}
            <LearningReportPanel courseId={id} />
            <ProgressPanel progress={progress} />
            <AssessmentPanel assessment={assessment} />
            <div className="learning-page__inner">
                <FeedbackBanner feedback={feedback} onDismiss={() => setFeedback(null)} />
                <div className="learning-card" key={`${id ?? "course"}:${unit?.id ?? "unit"}:${screen?.id ?? "screen"}`}>
                    {shouldUseMediaSplit(layout, elements) ? (
                        <MediaSplitLayout
                            elements={elements}
                            evaluation={evaluation}
                            behavior={behavior}
                            attempts={attempts}
                            onAction={handleAction}
                            telemetryContext={telemetryContext}
                        />
                    ) : (
                        <div
                            className={getLayoutClassName(layout)}
                            style={getLayoutStyle(layout)}
                        >
                            <ElementRenderer
                                elements={elements}
                                evaluation={evaluation}
                                behavior={behavior}
                                attempts={attempts}
                                onAction={handleAction}
                                telemetryContext={telemetryContext}
                            />
                        </div>
                    )}
                </div>
            </div>
        </div>
    );
}


function LearningReportPanel({ courseId }) {
    const [report, setReport] = useState(null);
    const [loadingReport, setLoadingReport] = useState(false);
    const [reportError, setReportError] = useState(null);

    async function loadReport() {
        setLoadingReport(true);
        setReportError(null);
        try {
            const activitySessionId = await startActivitySession();
            await flushActivityTelemetry();
            const response = await fetch(
                `/api/v1/learning/${encodeURIComponent(courseId)}/report`,
                { headers: { "X-Session-Id": activitySessionId } }
            );
            if (!response.ok) throw new Error(`HTTP ${response.status}`);
            setReport(await response.json());
        } catch (error) {
            setReportError(error.message || "Не удалось сформировать отчёт");
        } finally {
            setLoadingReport(false);
        }
    }

    const eventLabels = {
        screen_opened: "Открыт учебный экран",
        unit_context: "Контекст учебного шага",
        answer_submitted: "Ответ Евгении",
        mentoring_generated: "Реакция наставника",
        route_decided: "Решение о следующем шаге",
        screen_completed: "Шаг завершён",
        learner_action: "Действие Евгении",
        retry_used: "Повторная попытка",
        hint_used: "Подсказка",
        skip_used: "Пропуск шага",
        session_reset: "Начато повторное прохождение",
    };

    return (
        <section className="learning-report" aria-label="Отчёт прохождения">
            <button type="button" className="learning-button learning-button--secondary" onClick={loadReport} disabled={loadingReport}>
                {loadingReport ? "Формирую отчёт…" : report ? "Обновить отчёт прохождения" : "Отчёт прохождения"}
            </button>
            {reportError && <p className="learning-report__error" role="alert">{reportError}</p>}
            {report && (
                <div className="learning-report__body">
                    <h2>Полная траектория обучения</h2>
                    <div className={`learning-report__outcome ${report.passed ? "is-passed" : "is-not-passed"}`} role="status">
                        <strong>{report.passed ? "Критерии прохождения выполнены" : "Курс завершён, но критерии прохождения не выполнены"}</strong>
                        {report.passReason && <span>{report.passReason}</span>}
                    </div>
                    <div className="learning-report__summary">
                        <span>Событий: <strong>{report.summary.events}</strong></span>
                        <span>Шагов: <strong>{report.summary.unitsVisited}</strong></span>
                        <span>Ответов: <strong>{report.summary.answers}</strong></span>
                        <span>Верно: <strong>{report.summary.correctAnswers}</strong></span>
                        <span>Ошибок: <strong>{report.summary.incorrectAnswers}</strong></span>
                        <span>Переходов: <strong>{report.summary.routeDecisions}</strong></span>
                        <span>Событий упражнений: <strong>{report.summary.componentEvents ?? 0}</strong></span>
                        <span>Замеров попыток PhotoSingleChoice: <strong>{report.summary.photoChoiceAttempts ?? 0}</strong></span>
                    </div>
                    {report.diagnostics?.length > 0 && (
                        <div className="learning-report__diagnostics">
                            <strong>Замечания системы</strong>
                            {report.diagnostics.map((item, index) => <p key={`${item.code}-${index}`}>{item.message}</p>)}
                        </div>
                    )}
                    <ol className="learning-report__timeline">
                        {(report.timeline ?? []).map((event) => (
                            <li key={`${event.index}-${event.type}`}>
                                <time>{event.at ? new Date(event.at).toLocaleString() : ""}</time>
                                <strong>{eventLabels[event.type] || event.type}</strong>
                                {event.unitTitle && <span>{event.unitTitle}</span>}
                                {event.type === "answer_submitted" && (
                                    <span>{event.payload?.correct ? "Правильно" : "Ошибка"} · {event.payload?.operation || "операция не указана"} · ответ: {JSON.stringify(event.payload?.answer ?? event.payload?.optionId ?? null)}</span>
                                )}
                                {event.type === "route_decided" && (
                                    <span>{event.payload?.fromUnitId} → {event.payload?.toUnitId || "завершение"} · {event.payload?.reason}</span>
                                )}
                                {event.type === "mentoring_generated" && <span>{event.payload?.kind}: {event.payload?.message}</span>}
                            </li>
                        ))}
                    </ol>
                    {(report.componentTelemetry?.length > 0 || report.photoChoiceAttempts?.length > 0) && (
                        <section className="learning-report__component-telemetry">
                            <h3>Телеметрия компонентов упражнений</h3>
                            <p>Наблюдения интерфейса и времени реакции. Метрики PhotoSingleChoice агрегируются отдельно; правильность ответа по-прежнему определяется сервером.</p>
                            <ul>
                                {(report.componentTelemetry ?? []).map((event) => (
                                    <li key={`${event.index}-${event.type}-${event.at}`}>
                                        <time>{event.at ? new Date(event.at).toLocaleTimeString() : ""}</time>
                                        <strong>{event.type}</strong>
                                        <span>{event.payload?.exercise_type || "photo_single_choice"} · {event.payload?.task_id || event.payload?.task_instance_id || ""} · {event.payload?.interaction_type || event.payload?.selected_option_id || ""}</span>
                                    </li>
                                ))}
                            </ul>
                            <h4>Агрегированные метрики попыток PhotoSingleChoice</h4>
                            <pre>{JSON.stringify(report.photoChoiceAttempts ?? [], null, 2)}</pre>
                        </section>
                    )}
                    <details className="learning-report__raw">
                        <summary>Полные данные отчёта (JSON)</summary>
                        <pre>{JSON.stringify(report, null, 2)}</pre>
                    </details>
                </div>
            )}
        </section>
    );
}

function ProgressPanel({ progress }) {
    const units = (progress?.units ?? []).filter((item) => item.status !== "not_started");
    const total = progress?.total ?? 0;
    if (total === 0) return null;

const statusLabels = {
    in_progress: "В процессе",
    completed: "Выполнено",
    skipped: "Пропущен",
    incomplete: "Без ответа",
    incorrect: "Есть ошибка",
};
    const pct = total > 0 ? Math.round(((progress.completed ?? 0) / total) * 100) : 0;

    return (
        <section className="learning-route" aria-label="Маршрут обучения">
            <div className="learning-route__heading">
                <strong>Маршрут обучения</strong>
              <span>{progress.completed ?? 0} из {total} этапов выполнено</span>
            </div>

{(progress.incomplete > 0 ||
  progress.incorrect > 0 ||
  progress.skipped > 0) && (
    <div className="learning-route__outcomes" aria-live="polite">
        {progress.incomplete > 0 && (
            <span>Без ответа: {progress.incomplete}</span>
        )}
        {progress.incorrect > 0 && (
            <span>С ошибкой: {progress.incorrect}</span>
        )}
        {progress.skipped > 0 && (
            <span>Пропущено: {progress.skipped}</span>
        )}
    </div>
)}





            <div className="learning-route__track">
                <div className="learning-route__fill" style={{ width: `${pct}%` }} />
            </div>
            {units.length > 0 && (
                <div className="learning-route__items">
                    {units.map((item) => (
                        <div className="learning-route__item" key={item.unitId}>
                            <span>{item.title || item.unitId}</span>
                            <span>{statusLabels[item.status] || item.status}</span>
                            {item.attempts > 0 && <small>{item.correct} верно / {item.attempts} попыток</small>}
                        </div>
                    ))}
                </div>
            )}
            {progress.lastDecision && (
                <p className="learning-route__decision">
                    Последний переход: {progress.lastDecision.reason === "answer_correct" ? "правильный ответ" : progress.lastDecision.reason === "answer_incorrect" ? "ответ с ошибкой" : progress.lastDecision.reason === "forced_next" ? "пропуск этапа" : progress.lastDecision.reason === "course_finished" ? "завершение курса" : "переход по маршруту"}
                </p>
            )}
        </section>
    );
}

function AssessmentPanel({ assessment }) {
    const operations = assessment?.operations ?? [];
    if (operations.length === 0) return null;

    const labels = {
        identify_features: "Выделение признаков",
        recognize: "Распознавание",
        differentiate: "Различение",
        compare: "Сравнение",
        classify: "Классификация",
        explain: "Объяснение",
        describe: "Описание",
        transfer: "Перенос навыка",
    };
    const levels = {
        introduced: "Первые свидетельства",
        developing: "В развитии",
        proficient: "Уверенное выполнение",
        not_assessed: "Не оценивалось",
    };

    return (
        <section className="learning-assessment" aria-label="Оценка освоения операций">
            <div className="learning-assessment__heading">
                <strong>Освоение операций</strong>
                <span>{assessment.totalCorrect} / {assessment.totalAttempts} верных ответов</span>
            </div>
            <div className="learning-assessment__items">
                {operations.map((item) => (
                    <div className="learning-assessment__item" key={item.operation}>
                        <div className="learning-assessment__row">
                            <span>{labels[item.operation] || item.operation}</span>
                            <strong>{levels[item.level] || item.level}</strong>
                        </div>
                        <div className="learning-assessment__meta">
                            {item.correct} верно из {item.attempts}; упражнений: {item.exerciseCount}
                        </div>
                        <div className="learning-assessment__track">
                            <div className="learning-assessment__fill" style={{ width: `${Math.round(item.accuracy * 100)}%` }} />
                        </div>
                    </div>
                ))}
            </div>
            <p className="learning-assessment__note">
                Уровень оценивается по попыткам на разных упражнениях. «Освоено» пока не присваивается: для этого ещё нужны проверки самостоятельности и переноса навыка.
            </p>
        </section>
    );
}

function ProgressBar({ unit }) {
    const pct = Math.min(100, (unit.index / unit.total) * 100);
    return (
        <div className="learning-progress">
            <div className="learning-progress__inner">
                <div className="learning-progress__row">
                    <span className="learning-progress__module">
                        {unit.title || `Шаг ${unit.index}`}
                    </span>
                    <span className="learning-progress__counter">
                        {unit.index} / {unit.total}
                    </span>
                </div>
                <div className="learning-progress__track">
                    <div
                        className="learning-progress__fill"
                        style={{ width: `${pct}%` }}
                        title={`${unit.index} из ${unit.total}`}
                    />
                </div>
            </div>
        </div>
    );
}

function shouldUseMediaSplit(layout, elements) {
    if (!elements || elements.length === 0) return false;
    if (layout?.type === "media-split") return true;

    const imageEl = elements.find((el) => el.type === "image");
    if (!imageEl) return false;

    const imgSrc =
        imageEl.props?.src ||
        imageEl.src ||
        imageEl.data?.src ||
        (typeof imageEl.props === "string" ? imageEl.props : null);

    if (!imgSrc || typeof imgSrc !== "string" || imgSrc.length < 3) {
        return false;
    }

    const textBlocks = elements.filter(
        (el) => el.type === "text" || el.type === "heading"
    );
    if (textBlocks.length < 2) return false;

    const hasContent = textBlocks.some((el) => {
        const t =
            el.props?.text ||
            el.props?.markdown ||
            el.text ||
            el.markdown ||
            el.data?.text;
        return typeof t === "string" && t.trim().length > 0;
    });

    return hasContent;
}

function MediaSplitLayout({ elements, evaluation, behavior, attempts, onAction, telemetryContext }) {
    const imageIndex = elements.findIndex((el) => el.type === "image");
    const media = imageIndex >= 0 ? [elements[imageIndex]] : [];
    const content = elements.filter((_, i) => i !== imageIndex);

    const passProps = { evaluation, behavior, attempts, onAction, telemetryContext };

    return (
        <div className="learning-media-split">
            {media.length > 0 && (
                <div className="learning-media-split__media">
                    <ElementRenderer elements={media} {...passProps} />
                </div>
            )}
            <div className="learning-media-split__content">
                <ElementRenderer elements={content} {...passProps} />
            </div>
        </div>
    );
}

function getLayoutClassName(layout) {
    const type = layout.type ?? "stack";
    const classes = ["learning-layout", `learning-layout--${type}`];
    if (layout.direction) classes.push(`learning-layout--${layout.direction}`);
    if (layout.align) classes.push(`learning-layout--align-${layout.align}`);
    if (layout.justify) classes.push(`learning-layout--justify-${layout.justify}`);
    return classes.join(" ");
}

function getLayoutStyle(layout) {
    const style = {};
    if (layout.gap) style.gap = layout.gap;
    if (layout.padding) style.padding = layout.padding;
    return style;
}