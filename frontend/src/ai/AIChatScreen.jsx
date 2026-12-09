import React, { useEffect, useRef, useState } from "react";
import { apiFetch } from "../lib/api";
import "./ai-chat.css";

const ROLE_PROFILES = {
    curator: {
        title: "AI-куратор",
        assistantLabel: "AI-куратор",
        subtitle: "Диалог с AI-куратором SisFlow через внутренний AI Gateway.",
        inputLabel: "Сообщение AI-куратору",
        placeholder: "Напишите сообщение куратору…",
        welcome: {
            role: "assistant",
            content: "Здравствуйте! Я AI-куратор SisFlow. Можете задать вопрос, попросить объяснение или просто начать разговор.",
        },
    },
    trainer: {
        title: "Тренер SisFlow",
        assistantLabel: "Тренер",
        subtitle: "Персональное обучение: объяснения, разбор ошибок, практика и продолжение занятий с учётом учебного контекста.",
        inputLabel: "Сообщение Тренеру",
        placeholder: "Спросите, что хотите разобрать или изучить…",
        welcome: {
            role: "assistant",
            content: "Здравствуйте! Я Тренер SisFlow. Могу подробно объяснять темы, разбирать упражнения и ошибки, подбирать практику и возвращаться к тому, что мы уже изучали. С чего начнём?",
        },
    },
    psychologist: {
        title: "Психолог SisFlow",
        assistantLabel: "Психолог",
        subtitle: "Поддерживающий диалог и рефлексия с учётом доступного контекста SisFlow.",
        inputLabel: "Сообщение Психологу",
        placeholder: "Расскажите, что хотите обсудить…",
        welcome: {
            role: "assistant",
            content: "Здравствуйте. Я — Психолог SisFlow. Могу помочь бережно разобрать переживания, ситуацию и ваши мысли. Я не ставлю диагнозы и не делаю клинических выводов. С чего хотите начать?",
        },
    },
    owner: {
        title: "Хозяин SisFlow",
        assistantLabel: "Хозяин",
        subtitle: "Диалог владельца с SisFlow: архитектура, состояние системы и доступные возможности платформы.",
        inputLabel: "Сообщение Хозяину",
        placeholder: "Что хотите обсудить в SisFlow?",
        welcome: {
            role: "assistant",
            content: "Здравствуйте. Я — Хозяин SisFlow. Могу обсуждать устройство платформы, состояние проекта и доступные системные возможности. Я не буду утверждать, что выполнил действие, пока оно действительно не выполнено.",
        },
    },
};

export default function AIChatScreen({ fixedRole = "curator" }) {
    const role = Object.prototype.hasOwnProperty.call(ROLE_PROFILES, fixedRole) ? fixedRole : "curator";
    const profile = ROLE_PROFILES[role];
    // Keep the legacy curator key; give each additional role an independent conversation pointer.
    const storageKey = role === "curator" ? "sisflow.ai.conversation_id" : `sisflow.ai.conversation_id.${role}`;
    const [messages, setMessages] = useState([profile.welcome]);
    const [conversationId, setConversationId] = useState(() => window.localStorage.getItem(storageKey) || "");
    const [conversations, setConversations] = useState([]);
    const [draft, setDraft] = useState("");
    const [status, setStatus] = useState({ loading: true, enabled: false, provider: "", model: "" });
    const [sending, setSending] = useState(false);
    const [error, setError] = useState("");
    const [interventions, setInterventions] = useState([]);
    const [feedbackRatings, setFeedbackRatings] = useState({});
    const [feedbackComments, setFeedbackComments] = useState({});
    const [interventionBusy, setInterventionBusy] = useState("");
    const endRef = useRef(null);
    const inputRef = useRef(null);

    useEffect(() => {
        let active = true;
        apiFetch("/api/v1/ai/interventions")
            .then((result) => { if (active) setInterventions(result.interventions || []); })
            .catch(() => { if (active) setInterventions([]); });
        apiFetch("/api/v1/ai/status")
            .then((result) => { if (active) setStatus({ loading: false, ...result }); })
            .catch(() => { if (active) setStatus({ loading: false, enabled: false, provider: "", model: "" }); });
        apiFetch("/api/v1/ai/conversations")
            .then(async (history) => {
                if (!active) return;
                const items = (history.conversations || []).filter((item) => item.role === role);
                setConversations(items);
                const savedID = window.localStorage.getItem(storageKey) || "";
                const selected = items.find((item) => item.id === savedID) || items[0] || null;
                if (!selected) {
                    window.localStorage.removeItem(storageKey);
                    setConversationId("");
                    setMessages([profile.welcome]);
                    return;
                }
                try {
                    const data = await apiFetch(`/api/v1/ai/conversations/${selected.id}`);
                    if (!active) return;
                    if (data.conversation?.role !== role) throw new Error("Роль диалога не совпадает с текущим экраном.");
                    setConversationId(selected.id);
                    window.localStorage.setItem(storageKey, selected.id);
                    setMessages(data.messages?.length ? data.messages : [profile.welcome]);
                } catch {
                    if (!active) return;
                    setConversationId("");
                    window.localStorage.removeItem(storageKey);
                    setMessages([profile.welcome]);
                }
            })
            .catch(() => { if (active) setConversations([]); });
        return () => { active = false; };
    }, [role, storageKey, profile.welcome]);

    useEffect(() => {
        endRef.current?.scrollIntoView({ behavior: "smooth", block: "end" });
    }, [messages, sending]);

    function startNewConversation() {
        if (sending) return;
        window.localStorage.removeItem(storageKey);
        setConversationId("");
        setMessages([profile.welcome]);
        setDraft("");
        setError("");
    }

    async function openConversation(id) {
        if (sending || !id) return;
        setError("");
        try {
            const data = await apiFetch(`/api/v1/ai/conversations/${id}`);
            if (data.conversation?.role !== role) {
                throw new Error("Этот диалог принадлежит другой роли.");
            }
            setConversationId(id);
            window.localStorage.setItem(storageKey, id);
            setMessages(data.messages?.length ? data.messages : [profile.welcome]);
        } catch (requestError) {
            setError(requestError.message || "Не удалось открыть диалог.");
        }
    }

    async function refreshConversations() {
        try {
            const data = await apiFetch("/api/v1/ai/conversations");
            setConversations((data.conversations || []).filter((item) => item.role === role));
        } catch { /* The active conversation remains usable if the history list is unavailable. */ }
    }

    async function sendMessage(event) {
        event?.preventDefault();
        const content = draft.trim();
        if (!content || sending || !status.enabled) return;

        setMessages((current) => [...current, { role: "user", content }]);
        setDraft("");
        setSending(true);
        setError("");
        try {
            const result = await apiFetch("/api/v1/ai/chat", {
                method: "POST",
                json: { messages: [{ role: "user", content }], conversation_id: conversationId, role },
            });
            const nextConversationID = result.conversation_id || conversationId;
            setConversationId(nextConversationID);
            if (nextConversationID) window.localStorage.setItem(storageKey, nextConversationID);
            setMessages((current) => [...current, { role: "assistant", content: result.message }]);
            void refreshConversations();
            void refreshInterventions();
        } catch (requestError) {
            const failedConversationId = requestError.body?.conversation_id;
            if (failedConversationId) {
                setConversationId(failedConversationId);
                window.localStorage.setItem(storageKey, failedConversationId);
            }
            setError(requestError.message || "Не удалось получить ответ от ИИ.");
        } finally {
            setSending(false);
            inputRef.current?.focus();
        }
    }

    async function refreshInterventions() {
        try {
            const result = await apiFetch("/api/v1/ai/interventions");
            setInterventions(result.interventions || []);
        } catch { /* The chat remains usable when the intervention store is unavailable. */ }
    }

    async function updateIntervention(id, nextStatus) {
        setInterventionBusy(id);
        setError("");
        try {
            await apiFetch(`/api/v1/ai/interventions/${id}`, { method: "PATCH", json: { status: nextStatus } });
            await refreshInterventions();
        } catch (requestError) {
            setError(requestError.message || "Не удалось обновить предложение.");
        } finally {
            setInterventionBusy("");
        }
    }

    async function submitInterventionFeedback(id) {
        const usefulness = feedbackRatings[id];
        const comment = (feedbackComments[id] || "").trim();
        if (!usefulness && !comment) return;
        setInterventionBusy(id);
        setError("");
        try {
            await apiFetch(`/api/v1/ai/interventions/${id}/feedback`, {
                method: "POST",
                json: { usefulness: usefulness || null, comment },
            });
            setFeedbackComments((current) => ({ ...current, [id]: "" }));
            setFeedbackRatings((current) => { const next = { ...current }; delete next[id]; return next; });
            await refreshInterventions();
        } catch (requestError) {
            setError(requestError.message || "Не удалось сохранить отзыв.");
        } finally {
            setInterventionBusy("");
        }
    }

    function handleKeyDown(event) {
        if (event.key === "Enter" && !event.shiftKey) {
            event.preventDefault();
            void sendMessage();
        }
    }

    return (
        <section className="ai-chat" data-ai-role={role}>
            <header className="ai-chat__header">
                <div>
                    <p className="ai-chat__eyebrow">SISFLOW · AI</p>
                    <h1>{profile.title}</h1>
                    <p className="ai-chat__subtitle">{profile.subtitle}</p>
                </div>
                <div className="ai-chat__header-actions">
                    <button type="button" className="ai-chat__new" onClick={startNewConversation} disabled={sending}>Новый диалог</button>
                    <div className={`ai-chat__connection ${status.enabled ? "is-online" : "is-offline"}`}>
                        <span />
                        {status.loading ? "Проверка подключения" : status.enabled ? `${status.provider} · ${status.model}` : "ИИ не настроен"}
                    </div>
                </div>
            </header>

            {!status.loading && !status.enabled && (
                <div className="ai-chat__setup" role="status">
                    <strong>Внешний ИИ пока не подключён.</strong>
                    <span>На сервере задайте AI_API_KEY и AI_MODEL. Ключ хранится только на backend и не передаётся браузеру.</span>
                </div>
            )}

            <nav className="ai-chat__history" aria-label={`История диалогов: ${profile.title}`}>
                {conversations.slice(0, 12).map((item) => (
                    <button type="button" key={item.id} className={item.id === conversationId ? "is-active" : ""} onClick={() => void openConversation(item.id)} disabled={sending}>
                        {item.title || "Новый диалог"}
                    </button>
                ))}
                {conversations.length === 0 && <span className="ai-chat__history-empty">Пока нет сохранённых диалогов</span>}
            </nav>

            {interventions.length > 0 && <section className="ai-chat__interventions" aria-label="Предложения AI">
                <div className="ai-chat__interventions-heading">
                    <h2>Предложения AI</h2>
                    <span>Решение остаётся за вами</span>
                </div>
                {interventions.slice(0, 6).map((item) => <article className="ai-chat__intervention" key={item.id}>
                    <div className="ai-chat__intervention-top">
                        <strong>{item.title}</strong>
                        <span className={`ai-chat__intervention-status is-${item.status}`}>{({ pending: "Ожидает решения", accepted: "Принято", dismissed: "Отклонено", completed: "Завершено" })[item.status] || item.status}</span>
                    </div>
                    <p>{item.message}</p>
                    {item.status === "pending" && <div className="ai-chat__intervention-actions">
                        <button type="button" disabled={interventionBusy === item.id} onClick={() => updateIntervention(item.id, "accepted")}>Принять</button>
                        <button type="button" className="is-secondary" disabled={interventionBusy === item.id} onClick={() => updateIntervention(item.id, "dismissed")}>Отклонить</button>
                    </div>}
                    {item.status === "accepted" && <div className="ai-chat__intervention-actions">
                        <button type="button" disabled={interventionBusy === item.id} onClick={() => updateIntervention(item.id, "completed")}>Отметить выполненным</button>
                    </div>}
                    <div className="ai-chat__feedback">
                        <span>Насколько это предложение было полезно?</span>
                        <div className="ai-chat__rating" role="group" aria-label="Оценка полезности от 1 до 5">
                            {[1, 2, 3, 4, 5].map((rating) => <button type="button" key={rating} className={feedbackRatings[item.id] === rating ? "is-selected" : ""} aria-pressed={feedbackRatings[item.id] === rating} onClick={() => setFeedbackRatings((current) => ({ ...current, [item.id]: rating }))}>{rating}</button>)}
                        </div>
                        <div className="ai-chat__feedback-submit">
                            <input value={feedbackComments[item.id] || ""} maxLength={1000} placeholder="Комментарий (необязательно)" onChange={(event) => setFeedbackComments((current) => ({ ...current, [item.id]: event.target.value }))} />
                            <button type="button" className="is-secondary" disabled={interventionBusy === item.id || (!feedbackRatings[item.id] && !(feedbackComments[item.id] || "").trim())} onClick={() => submitInterventionFeedback(item.id)}>Отправить отзыв</button>
                        </div>
                    </div>
                </article>)}
            </section>}

            <div className="ai-chat__conversation" aria-live="polite">
                {messages.map((message, index) => (
                    <article className={`ai-chat__message ai-chat__message--${message.role}`} key={`${index}-${message.role}`}>
                        <div className="ai-chat__message-label">{message.role === "assistant" ? profile.assistantLabel : "Вы"}</div>
                        <div className="ai-chat__bubble">{message.content}</div>
                    </article>
                ))}
                {sending && (
                    <article className="ai-chat__message ai-chat__message--assistant">
                        <div className="ai-chat__message-label">{profile.assistantLabel}</div>
                        <div className="ai-chat__bubble ai-chat__typing">Формирую ответ…</div>
                    </article>
                )}
                <div ref={endRef} />
            </div>

            {error && <div className="ai-chat__error" role="alert">{error}</div>}

            <form className="ai-chat__composer" onSubmit={sendMessage}>
                <textarea
                    ref={inputRef}
                    value={draft}
                    onChange={(event) => setDraft(event.target.value)}
                    onKeyDown={handleKeyDown}
                    placeholder={status.enabled ? profile.placeholder : "Сначала настройте подключение внешнего ИИ"}
                    rows={2}
                    maxLength={8000}
                    disabled={!status.enabled || sending}
                    aria-label={profile.inputLabel}
                />
                <button type="submit" disabled={!status.enabled || sending || !draft.trim()}>
                    {sending ? "Отправка…" : "Отправить"}
                </button>
                <small>Enter — отправить · Shift+Enter — новая строка</small>
            </form>
            <p className="ai-chat__privacy">История диалога сохраняется в SisFlow. Долговременная память пополняется по явной команде «Запомни…».</p>
        </section>
    );
}
