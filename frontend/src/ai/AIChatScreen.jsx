import React, { useEffect, useRef, useState } from "react";
import { apiFetch } from "../lib/api";
import "./ai-chat.css";

const WELCOME = {
    role: "assistant",
    content: "Здравствуйте! Я AI-куратор SisFlow. Можете задать вопрос, попросить объяснение или просто начать разговор. Сейчас я отвечаю через подключённую внешнюю ИИ-модель.",
};


function buildRequestHistory(messages) {
    const recent = messages.slice(1).slice(-24);
    const selected = [];
    let totalChars = 0;
    for (let index = recent.length - 1; index >= 0; index -= 1) {
        const message = recent[index];
        const size = Array.from(message.content).length;
        if (selected.length > 0 && totalChars + size > 32000) break;
        selected.unshift(message);
        totalChars += size;
    }
    return selected;
}

export default function AIChatScreen() {
    const [messages, setMessages] = useState([WELCOME]);
    const [draft, setDraft] = useState("");
    const [status, setStatus] = useState({ loading: true, enabled: false, provider: "", model: "" });
    const [sending, setSending] = useState(false);
    const [error, setError] = useState("");
    const endRef = useRef(null);
    const inputRef = useRef(null);

    useEffect(() => {
        let active = true;
        apiFetch("/api/v1/ai/status")
            .then((result) => {
                if (active) setStatus({ loading: false, ...result });
            })
            .catch(() => {
                if (active) setStatus({ loading: false, enabled: false, provider: "", model: "" });
            });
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
                json: { messages: buildRequestHistory(nextMessages) },
            });
            setMessages((current) => [...current, { role: "assistant", content: result.message }]);
        } catch (requestError) {
            setError(requestError.message || "Не удалось получить ответ от ИИ.");
        } finally {
            setSending(false);
            inputRef.current?.focus();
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
            <p className="ai-chat__privacy">На этом первом этапе история диалога хранится только в состоянии открытой страницы. Серверное сохранение и долговременная память будут добавлены отдельными компонентами.</p>
        </section>
    );
}
