import React, { useEffect, useState } from "react";

import Icon from "./Icon";
import { NavLink, Link, useLocation } from "react-router-dom";

const NAV_ITEMS = [
    { to: "/lessons", label: "Lessons", icon: "book" },
    { to: "/progress", label: "Progress", icon: "chart" },
    { to: "/history", label: "Activity History", icon: "clock" },
    { to: "/practice", label: "Practice", icon: "edit", badge: "Hotspot" },
    { to: "/learning", label: "Learning Path", icon: "cap" },
    { to: "/settings", label: "Settings", icon: "settings" },
];

// SisFlow conditioning-экраны — отдельная группа, чтобы визуально выделить
// сисси-специфичные практики (аффирмации, квесты, дневник) от учебных модулей.
const SISFLOW_ITEMS = [
    { to: "/flow/quests", label: "Дневные квесты", icon: "sparkle" },
    { to: "/flow/affirmations", label: "Аффирмации", icon: "sparkle" },
    { to: "/flow/diary", label: "Дневник рефлексии", icon: "book" },
];

export default function Sidebar() {
    const location = useLocation();
    const match = /^\/learning\/([^/]+)/.exec(location.pathname);
    const courseID = match ? match[1] : null;

    if (courseID) {
        return <CourseTreeSidebar courseID={courseID} />;
    }

    return <DefaultSidebar />;
}

function Logo() {
    return (
        <div className="app__logo">
            <div className="app__logo-mark">S</div>
            <div className="app__logo-text">
                <span className="app__logo-title">SisFlow</span>
                <span className="app__logo-sub">Couture Academy</span>
            </div>
        </div>
    );
}

function UserCard() {
    return (
        <div className="app__user">
            <div className="app__user-card">
                <div className="app__user-avatar">ER</div>
                <div className="app__user-info">
                    <div className="app__user-name">Elena Rostova</div>
                    <div className="app__user-role">Master Stylist</div>
                </div>
                <button type="button" className="app__user-logout" title="Выход">
                    <Icon name="logout" size={18} />
                </button>
            </div>
        </div>
    );
}

function DefaultSidebar() {
    return (
        <aside className="app__sidebar">
            <Logo />
            <nav className="app__nav">
                {NAV_ITEMS.map((item) => (
                    <NavLink
                        key={item.to}
                        to={item.to}
                        className={({ isActive }) =>
                            "app__nav-item" + (isActive ? " is-active" : "")
                        }
                    >
                        <span className="app__nav-icon">
                            <Icon name={item.icon} size={20} />
                        </span>
                        <span className="app__nav-label">{item.label}</span>
                        {item.badge && (
                            <span className="app__nav-badge">{item.badge}</span>
                        )}
                    </NavLink>
                ))}
            </nav>

            <div className="app__nav-group">
                <div className="app__nav-group-label">SisFlow</div>
                <nav className="app__nav">
                    {SISFLOW_ITEMS.map((item) => (
                        <NavLink
                            key={item.to}
                            to={item.to}
                            className={({ isActive }) =>
                                "app__nav-item" + (isActive ? " is-active" : "")
                            }
                        >
                            <span className="app__nav-icon">
                                <Icon name={item.icon} size={20} />
                            </span>
                            <span className="app__nav-label">{item.label}</span>
                        </NavLink>
                    ))}
                </nav>
            </div>

            <UserCard />
        </aside>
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
            .then((data) => {
                if (!cancelled) setTree(data);
            })
            .catch(() => {
                if (!cancelled) setTree(null);
            })
            .finally(() => {
                if (!cancelled) setLoading(false);
            });

        return () => {
            cancelled = true;
        };
    }, [courseID]);

    return (
        <aside className="app__sidebar app__sidebar--tree">
            <Logo />
            <NavLink to="/learning" className="app__nav-item app__back">
                <span className="app__nav-icon">
                    <Icon name="arrowLeft" size={20} />
                </span>
                <span className="app__nav-label">Все курсы</span>
            </NavLink>

            {loading && <div className="app__tree-loading">Загрузка…</div>}

            {!loading && tree && (
                <>
                    <div className="app__tree-title">{tree.title}</div>
<TreeSection label="Теория" units={tree.units.filter(u => u.type !== "exercise")} courseID={courseID} />
<TreeSection label="Упражнения" units={tree.units.filter(u => u.type === "exercise")} courseID={courseID} />
                </>
            )}

            {!loading && !tree && (
                <div className="app__tree-loading">Не удалось загрузить</div>
            )}
        </aside>
    );
}

function TreeSection({ label, units, courseID }) {
    if (units.length === 0) return null;
    return (
        <div className="app__tree-section">
            <div className="app__tree-section-label">{label}</div>
            <nav className="app__tree">
                {units.map((u, i) => (
                    <TreeItem key={u.id} unit={u} index={i + 1} courseID={courseID} />
                ))}
            </nav>
        </div>
    );
}

function TreeItem({ unit, index, courseID }) {
    const icon = iconForType(unit.type);
    return (
        <Link
            to={`/learning/${encodeURIComponent(courseID)}?unit=${encodeURIComponent(unit.id)}`}
            className="app__tree-item"
            title={unit.title}
        >
            <span className="app__tree-num">{index}</span>
            <span className="app__tree-icon">
                <Icon name={icon} size={14} />
            </span>
            <span className="app__tree-label">{unit.title}</span>
        </Link>
    );
}

function iconForType(type) {
    switch (type) {
        case "welcome":
            return "sparkle";
        case "topic":
            return "book";
        case "exercise":
            return "edit";
        case "summary":
            return "check";
        default:
            return "book";
    }
}