import React from "react";
import { useLocation } from "react-router-dom";
import Icon from "./Icon";
import { useLearning } from "./LearningContext";

import { useNavigate } from "react-router-dom";


function headerInfo(pathname) {
    if (pathname === "/lessons") return { title: "Каталог уроков и теорий" };
    if (pathname === "/course-authoring") return { title: "Конструктор курсов" };
    if (pathname === "/progress") return { title: "Прогресс" };
    if (pathname === "/practice") return { title: "Упражнения" };
    if (pathname === "/settings") return { title: "Настройки" };
    if (pathname === "/") return { title: "Курсы" };
    return { title: "SisFlow" };
}

export default function Header() {
    const location = useLocation();
    const { unit, courseID, headerOverride } = useLearning();

    const learnMatch = /^\/learning\/([^/]+)/.exec(location.pathname);
    // внутри компонента Header:
    const navigate = useNavigate();
    let info;
    if (headerOverride) {
        info = headerOverride;
    } else if (learnMatch) {
        info = {
            title: unit?.title || "Learning",
            badge: courseID || learnMatch[1],
        };
    } else {
        info = headerInfo(location.pathname);
    }

    return (
        <header className="app__header">
            <div className="app__header-left">
                <div className="app__breadcrumb">{info.title}</div>
                {info.badge && <span className="app__badge">{info.badge}</span>}
            </div>

            <div className="app__header-actions">
                <button
                    type="button"
                    className="app__icon-btn"
                    title="Словарь"
                    onClick={() => navigate("/glossary")}
                >
                    <Icon name="library" size={20} />
                </button>
                <button type="button" className="app__icon-btn" title="Библиотека">
                    <Icon name="library" size={20} />
                </button>
                <button type="button" className="app__icon-btn" title="Уведомления">
                    <Icon name="bell" size={20} />
                </button>
                <button type="button" className="app__icon-btn" title="Профиль">
                    <Icon name="user" size={20} />
                </button>
            </div>
        </header>
    );
}