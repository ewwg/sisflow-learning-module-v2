# Патч 1: learning_handler.go — прогресс с бэкенда

**Зачем:** фронтенд сейчас угадывает прогресс регэкспом по ID юнита. Добавляем `unit.index` / `unit.total` / заголовок курса в ответ.

```go
type learningResponse struct {
	Course     learningCourseResponse `json:"course"`
	Unit       *learningUnitResponse  `json:"unit,omitempty"`
	Screen     learningScreenResponse `json:"screen"`
	State      string                 `json:"state"`
	Evaluation *learningEvaluation    `json:"evaluation,omitempty"`
	Behavior   map[string]any         `json:"behavior,omitempty"`
	Feedback   *learningFeedback      `json:"feedback,omitempty"`
	Attempts   int                    `json:"attempts,omitempty"`
}

type learningUnitResponse struct {
	ID    string `json:"id"`
	Index int    `json:"index"` // 1-based, позиция в курсе
	Total int    `json:"total"` // всего юнитов в курсе
	Title string `json:"title,omitempty"`
}
```

В `buildResponse()` после `CurrentUnit()`:

```go
// TODO: подставьте реальные имена методов из course_bundle.go.
// Ожидается, что runtime хранит загруженный курс:
// course := h.runtime.Course()          -> { ID, Title, Version, Units []Unit }
unitIndex := 0
unitTotal := 0
if course, err := h.runtime.Course(); err == nil {
	unitTotal = len(course.Units)
	for i, u := range course.Units {
		if u.ID == unit.ID {
			unitIndex = i + 1
			break
		}
	}
	response.Course = learningCourseResponse{
		ID:      course.ID,
		Version: course.Version,
		Title:   course.Title,
		Entry:   course.Entry,
	}
	response.Unit = &learningUnitResponse{
		ID:    unit.ID,
		Index: unitIndex,
		Total: unitTotal,
	}
} else {
	response.Course = learningCourseResponse{ID: unit.ID}
}
```

Заодно: сейчас `Course.ID` заполняется ID юнита (`unit.ID`) — это баг, курс и юнит перепутаны. Версия/Title/Entry — пустые. Патч выше это исправляет.

---

# Патч 2: LearningScreen.jsx — убрать хардкод прогресса

**Зачем:** `MODULE_NAMES`, `MODULE_STEPS`, `parseUnitProgress` работают только для одного курса. Удаляем всё, берём `unit.index/total` из API (патч 1).

```jsx
import React, { useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import ElementRenderer from "./ElementRenderer";
import FeedbackBanner from "./FeedbackBanner";
import "./styles/index.css";

function getSessionId() {
    let id = localStorage.getItem("sisflow_session_id");
    if (!id) {
        id =
            typeof crypto !== "undefined" && crypto.randomUUID
                ? crypto.randomUUID()
                : "s-" + Date.now() + "-" + Math.random().toString(36).slice(2);
        localStorage.setItem("sisflow_session_id", id);
    }
    return id;
}

export default function LearningScreen() {
    const { id } = useParams();

    const [screen, setScreen] = useState(null);
    const [evaluation, setEvaluation] = useState(null);
    const [behavior, setBehavior] = useState(null);
    const [feedback, setFeedback] = useState(null);
    const [attempts, setAttempts] = useState(0);
    const [unit, setUnit] = useState(null);
    const [state, setState] = useState("active");
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState(null);

    useEffect(() => {
        let cancelled = false;
        setLoading(true);
        setError(null);

        fetch(`/api/v1/learning/${encodeURIComponent(id)}`, {
            headers: { "X-Session-Id": getSessionId() },
        })
            .then((r) => (r.ok ? r.json() : Promise.reject(new Error(`HTTP ${r.status}`))))
            .then((data) => {
                if (cancelled) return;
                applyResponse(data);
            })
            .catch((err) => {
                if (!cancelled) setError(err.message || "Не удалось загрузить урок");
            })
            .finally(() => {
                if (!cancelled) setLoading(false);
            });

        return () => { cancelled = true; };
    }, [id]);

    function applyResponse(data) {
        setScreen(data.screen ?? null);
        setEvaluation(data.evaluation ?? null);
        setBehavior(data.behavior ?? null);
        setFeedback(data.feedback ?? null);
        setAttempts(data.attempts ?? 0);
        setUnit(data.unit ?? null);
        setState(data.state ?? "active");
    }

    async function handleAction(action, input = {}) {
        setError(null);
        try {
            const response = await fetch(
                `/api/v1/learning/${encodeURIComponent(id)}`,
                {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json",
                        "X-Session-Id": getSessionId(),
                    },
                    body: JSON.stringify({
                        action,
                        elementId: input.elementId,
                        optionId: input.optionId,
                        answer: input.answer,
                    }),
                }
            );
            if (!response.ok) throw new Error(`HTTP ${response.status}`);
            applyResponse(await response.json());
        } catch (err) {
            setError(err.message || "Не удалось выполнить действие");
        }
    }

    if (loading) return <div className="learning-page__loading">Загрузка…</div>;

    if (error) {
        return (
            <main className="learning-page">
                <div className="learning-page__error" role="alert">{error}</div>
            </main>
        );
    }

    if (state === "finished") {
        return (
            <main className="learning-page">
                <div className="learning-finished">
                    <div className="learning-finished__mark">✓</div>
                    <h1>Курс завершён</h1>
                    <p>Ты прошёл все задания курса.</p>
                    <button
                        type="button"
                        className="learning-button learning-button--primary"
                        onClick={() => handleAction("reset")}
                    >
                        Пройти заново
                    </button>
                </div>
            </main>
        );
    }

    if (!screen) {
        return (
            <main className="learning-page">
                <div className="learning-page__error">Экран отсутствует.</div>
            </main>
        );
    }

    const layout = screen.layout ?? {};
    const elements = Array.isArray(screen.elements) ? screen.elements : [];

    return (
        <main className="learning-page">
            {unit && unit.total > 0 && <ProgressBar unit={unit} />}
            <div className="learning-page__inner">
                <FeedbackBanner feedback={feedback} onDismiss={() => setFeedback(null)} />
                <div className="learning-card" key={unit?.id ?? "unit"}>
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
                        />
                    </div>
                </div>
            </div>
        </main>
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
```

Удалены: `MODULE_NAMES`, `MODULE_STEPS`, `TOTAL_STEPS`, `parseUnitProgress`, `overallIndex` (~50 строк хардкода). Прогресс-бар теперь появляется для любого курса.

---

# Патч 3: appshell.css — дизайн-токены

**Зачем:** 30+ вхождений цветов руками. После этого смена акцента под курс = две переменные на `<html>`.

Замените начало файла и все вхождения цветов на переменные:

```css
:root {
    /* нейтральная база — одна для всей платформы */
    --bg: #fcf8f6;
    --card: #ffffff;
    --soft: #faf5f2;
    --line: #f2e6e1;
    --ink: #2a211d;
    --sub: #8c7870;
    --sub-2: #b08d83;

    /* акцент курса — меняется через data-атрибут */
    --accent: #bc7c6c;
    --accent-soft: #faf5f2;

    --radius: 14px;
    --radius-sm: 10px;
    --font-serif: "Playfair Display", Georgia, serif;
}

/* Смена акцента под курс: достаточно на <html data-course="pattern">
   повесить override — или подставлять из JS при загрузке курса */
[data-course="pattern"] { --accent: #a9744f; --accent-soft: #f3eae1; }
[data-course="color"]    { --accent: #8e7ba8; --accent-soft: #efeaf4; }
[data-course="fabrics"]  { --accent: #5e8b99; --accent-soft: #e8f0f2; }
```

Дальше — механическая замена по всему файлу (и в `learning/styles/*.css`):

| Было | Стало |
|---|---|
| `#fcf8f6` (фон) | `var(--bg)` |
| `#fff` (карточки) | `var(--card)` |
| `#faf5f2` (hover/soft) | `var(--soft)` |
| `#f2e6e1` (линии) | `var(--line)` |
| `#2a211d` (текст) | `var(--ink)` |
| `#8c7870` (втор. текст) | `var(--sub)` |
| `#b08d83` (лейблы) | `var(--sub-2)` |
| `#bc7c6c` (акцент) | `var(--accent)` |
| `border-radius: 14px` | `var(--radius)` |
| `"Playfair Display", Georgia, serif` | `var(--font-serif)` |

Примеры итоговых правил (вместо существующих):

```css
.app { display: flex; min-height: 100vh; background: var(--bg); color: var(--ink); }
.app__sidebar { background: var(--card); border-right: 1px solid var(--line); }
.app__nav-item:hover { background: var(--soft); color: var(--ink); }
.app__nav-item.is-active { background: var(--accent-soft); color: var(--accent); font-weight: 600; }
.app__icon-btn:hover { background: var(--soft); border-color: var(--accent); }
.app__tree-icon, .app__logo { color: var(--accent); }
```

---

# Патч 4: Sidebar.jsx — иконки lucide + карточка пользователя

**Установка:** `npm i lucide-react`

```jsx
import React, { useEffect, useState } from "react";
import { NavLink, useLocation } from "react-router-dom";
import {
    BookOpen, TrendingUp, Pencil, GraduationCap, Settings,
    ArrowLeft, FileText, Check, Sparkles, PenLine,
} from "lucide-react";

const NAV_ITEMS = [
    { to: "/lessons", label: "Lessons", Icon: BookOpen },
    { to: "/progress", label: "Progress", Icon: TrendingUp },
    { to: "/practice", label: "Practice", Icon: Pencil },
    { to: "/learning", label: "Learning", Icon: GraduationCap },
    { to: "/settings", label: "Settings", Icon: Settings },
];

export default function Sidebar() {
    const location = useLocation();
    const match = /^\/learning\/([^/]+)/.exec(location.pathname);
    const courseID = match ? match[1] : null;

    if (courseID) return <CourseTreeSidebar courseID={courseID} />;
    return <DefaultSidebar />;
}

function NavIcon({ Icon }) {
    return <Icon className="app__nav-icon" size={18} strokeWidth={1.8} />;
}

function DefaultSidebar() {
    return (
        <aside className="app__sidebar">
            <div className="app__logo">SisFlow</div>
            <nav className="app__nav">
                {NAV_ITEMS.map(({ to, label, Icon }) => (
                    <NavLink
                        key={to}
                        to={to}
                        className={({ isActive }) =>
                            "app__nav-item" + (isActive ? " is-active" : "")
                        }
                    >
                        <NavIcon Icon={Icon} />
                        <span className="app__nav-label">{label}</span>
                    </NavLink>
                ))}
            </nav>
            <UserCard />
        </aside>
    );
}

function UserCard() {
    return (
        <div className="app__user">
            <div className="app__user-avatar">ЕЯ</div>
            <div className="app__user-meta">
                <span className="app__user-name">Евгений</span>
                <span className="app__user-level">Уровень 4 · Стилист</span>
            </div>
        </div>
    );
}

function CourseTreeSidebar({ courseID }) {
    const [tree, setTree] = useState(null);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        let cancelled = false;
        setLoading(true);

        fetch(`/api/v1/course-tree/${encodeURIComponent(courseID)}`)
            .then((r) => (r.ok ? r.json() : Promise.reject(r.status)))
            .then((data) => { if (!cancelled) setTree(data); })
            .catch(() => { if (!cancelled) setTree(null); })
            .finally(() => { if (!cancelled) setLoading(false); });

        return () => { cancelled = true; };
    }, [courseID]);

    return (
        <aside className="app__sidebar app__sidebar--tree">
            <div className="app__logo">SisFlow</div>

            <NavLink to="/learning" className="app__nav-item app__back">
                <NavIcon Icon={ArrowLeft} />
                <span className="app__nav-label">Все курсы</span>
            </NavLink>

            {loading && <div className="app__tree-loading">Загрузка…</div>}

            {!loading && tree && (
                <>
                    <div className="app__tree-title">{tree.title}</div>
                    <TreeSection label="Теория" units={tree.units.filter((u) => u.type !== "exercise")} />
                    <TreeSection label="Упражнения" units={tree.units.filter((u) => u.type === "exercise")} />
                </>
            )}

            {!loading && !tree && (
                <div className="app__tree-loading">Не удалось загрузить</div>
            )}
            <UserCard />
        </aside>
    );
}

function TreeSection({ label, units }) {
    if (units.length === 0) return null;
    return (
        <div className="app__tree-section">
            <div className="app__tree-section-label">{label}</div>
            <nav className="app__tree">
                {units.map((u, i) => <TreeItem key={u.id} unit={u} index={i + 1} />)}
            </nav>
        </div>
    );
}

function TreeItem({ unit, index }) {
    const Icon = iconForType(unit.type);
    return (
        <button type="button" className="app__tree-item" title={unit.title}>
            <span className="app__tree-num">{index}</span>
            <span className="app__tree-icon"><Icon size={14} strokeWidth={1.8} /></span>
            <span className="app__tree-label">{unit.title}</span>
        </button>
    );
}

function iconForType(type) {
    switch (type) {
        case "welcome": return Sparkles;
        case "topic": return FileText;
        case "exercise": return PenLine;
        case "summary": return Check;
        default: return PenLine;
    }
}
```

Добавить в `appshell.css` (патч 3):

```css
.app__user {
    margin-top: auto;
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px;
    border-radius: var(--radius);
    background: var(--soft);
    border: 1px solid var(--line);
}
.app__sidebar--tree .app__user { margin-top: 16px; }
.app__user-avatar {
    width: 34px; height: 34px; border-radius: 50%;
    background: var(--accent-soft); color: var(--accent);
    display: flex; align-items: center; justify-content: center;
    font-size: 12px; font-weight: 700;
}
.app__user-meta { display: flex; flex-direction: column; line-height: 1.3; min-width: 0; }
.app__user-name { font-size: 13px; font-weight: 700; color: var(--ink); }
.app__user-level { font-size: 11px; color: var(--sub); }
```

---

# Патч 5: Header.jsx — иконки + заголовок курса из API

```jsx
import React from "react";
import { Bell, User } from "lucide-react";

export default function Header() {
    return (
        <header className="app__header">
            <div className="app__breadcrumb">SisFlow</div>
            <div className="app__header-actions">
                <button type="button" className="app__icon-btn" title="Notifications">
                    <Bell size={17} strokeWidth={1.8} />
                </button>
                <button type="button" className="app__icon-btn" title="Profile">
                    <User size={17} strokeWidth={1.8} />
                </button>
            </div>
        </header>
    );
}
```

**Следующий шаг для Header** (когда патч 1 заработает): заголовок курса/юнита передавать из `LearningScreen` через контекст или подъём состояния — сейчас `breadcrumbFor` с регэкспом по pathname заменяется на `course.title` из ответа API. CSS-дополнение:

```css
.app__icon-btn {
    display: flex; align-items: center; justify-content: center;
    color: var(--sub);
}
```

---

# Порядок внедрения

1. **Патч 1** (Go) → проверить `GET /api/v1/learning/hotspot-001-020` показывает `unit.index/total` и `course.title`
2. **Патч 2** (React) → прогресс-бар работает для всех курсов
3. **Патч 3** (CSS) → токены, визуал не меняется, но появляется управляемость
4. **Патчи 4–5** → `npm i lucide-react`, иконки и карточка пользователя
5. Отдельно: наполнить `contents` в `default.json` (исправить `"data": {"data": ...}` → `"data": {"text": ...}`) — удобно через ваш `cmd/content-converter`