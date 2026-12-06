import React, { useEffect, useRef, useState } from "react";
import { apiFetch } from "../lib/api";
import "./ai-chat.css";

const WELCOME = {
    role: "assistant",
    content: "Здравствуйте! Я AI-куратор SisFlow. Можете задать вопрос, попросить объяснение или просто начать разговор. Сейчас я отвечаю через подключённую внешнюю ИИ-модель.",
};


export default function AIChatScreen() {
    const [messages, setMessages] = useState([WELCOME]);
    const [conversationId, setConversationId] = useState(() => window.localStorage.getItem("sisflow.ai.conversation_id") || "");
    const [conversations, setConversations] = useState([]);
    const [role, setRole] = useState("curator");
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
                const items = history.conversations || [];
                setConversations(items);
                let selected = conversationId;
                if (!selected && items.length) selected = items[0].id;
                if (selected) {
                    try {
                        const data = await apiFetch(`/api/v1/ai/conversations/${selected}`);
                        if (active) { setConversationId(selected); window.localStorage.setItem("sisflow.ai.conversation_id", selected); setMessages(data.messages?.length ? data.messages : [WELCOME]); setRole(data.conversation?.role || "curator"); }
                    } catch { if (active) { setConversationId(""); window.localStorage.removeItem("sisflow.ai.conversation_id"); } }
                }
            })
            .catch(() => { if (active) setConversations([]); });
        return () => { active = false; };
    }, []);

    useEffect(() => {
        endRef.current?.scrollIntoView({ behavior: "smooth", block: "end" });
    }, [messages, sending]);

    async function sendMessage(event) {
        event?.preventDefault();
        const content = draft.trim();
        if (!content || sending || !status.enabled) return;

        const nextMessages = [...messages, { role: "user", content }];
        setMessages(nextMessages);
        setDraft("");
        setSending(true);
        setError("");
        try {
            const result = await apiFetch("/api/v1/ai/chat", {
                method: "POST",
                json: { messages: [{ role: "user", content }], conversation_id: conversationId, role },
            });
            setConversationId(result.conversation_id || conversationId);
            if (result.conversation_id) window.localStorage.setItem("sisflow.ai.conversation_id", result.conversation_id);
            setMessages((current) => [...current, { role: "assistant", content: result.message }]);
            apiFetch("/api/v1/ai/conversations").then((data) => setConversations(data.conversations || [])).catch(() => {});
            refreshInterventions();
        } catch (requestError) {
            const failedConversationId = requestError.body?.conversation_id;
            if (failedConversationId) { setConversationId(failedConversationId); window.localStorage.setItem("sisflow.ai.conversation_id", failedConversationId); }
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
        <section className="ai-chat">
            <header className="ai-chat__header">
                <div>
                    <p className="ai-chat__eyebrow">SISFLOW · AI</p>
                    <h1>AI-куратор</h1>
                    <p className="ai-chat__subtitle">Диалог с внешней ИИ-моделью через внутренний AI Gateway SisFlow.</p>
                </div>
                <div className={`ai-chat__connection ${status.enabled ? "is-online" : "is-offline"}`}>
                    <span />
                    {status.loading ? "Проверка подключения" : status.enabled ? `${status.provider} · ${status.model}` : "ИИ не настроен"}
                </div>
            </header>

            {!status.loading && !status.enabled && (
                <div className="ai-chat__setup" role="status">
                    <strong>Внешний ИИ пока не подключён.</strong>
                    <span>На сервере задайте AI_API_KEY и AI_MODEL. Ключ хранится только на backend и не передаётся браузеру.</span>
                </div>
            )}

            {conversations.length > 0 && <nav className="ai-chat__history" aria-label="История диалогов">
                {conversations.slice(0, 12).map((item) => <button type="button" key={item.id} className={item.id === conversationId ? "is-active" : ""} onClick={async () => { if (sending) return; try { const data = await apiFetch(`/api/v1/ai/conversations/${item.id}`); setConversationId(item.id); window.localStorage.setItem("sisflow.ai.conversation_id", item.id); setMessages(data.messages?.length ? data.messages : [WELCOME]); setRole(data.conversation?.role || "curator"); setError(""); } catch (e) { setError(e.message || "Не удалось открыть диалог."); } }}>{item.title || "Новый диалог"}</button>)}
            </nav>}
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
                        <div className="ai-chat__message-label">{message.role === "assistant" ? "AI-куратор" : "Вы"}</div>
                        <div className="ai-chat__bubble">{message.content}</div>
                    </article>
                ))}
                {sending && (
                    <article className="ai-chat__message ai-chat__message--assistant">
                        <div className="ai-chat__message-label">AI-куратор</div>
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
                    placeholder={status.enabled ? "Напишите сообщение…" : "Сначала настройте подключение внешнего ИИ"}
                    rows={2}
                    maxLength={8000}
                    disabled={!status.enabled || sending}
                    aria-label="Сообщение AI-куратору"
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
