import React, { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import "./learning-list.css";

export default function LearningListScreen() {
    const [courses, setCourses] = useState([]);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        fetch("/api/v1/courses")
            .then((r) => r.json())
            .then((d) => setCourses(d.courses || []))
            .catch(() => setCourses([]))
            .finally(() => setLoading(false));
    }, []);

    if (loading) return <div className="learning-list__loading">Загрузка…</div>;

    return (
        <div className="learning-list">
            <header className="learning-list__head">
                <h1 className="learning-list__title">Обучение</h1>
                <p className="learning-list__sub">
                    Выберите курс, чтобы продолжить или начать обучение.
                </p>
            </header>

            <div className="learning-list__grid">
                {courses.map((c) => {
                    const id = c.id || c.courseId;
                    const lastUnit = localStorage.getItem(`sisflow_last_unit_${id}`);
                    return (
                        <div key={id} className="learning-list__card">
                            <h3 className="learning-list__card-title">
                                {c.title || id}
                            </h3>
                            {c.description && (
                                <p className="learning-list__card-desc">{c.description}</p>
                            )}
                            <Link
                                to={`/learning/${id}`}
                                className="learning-list__card-btn"
                            >
                                {lastUnit ? "Продолжить" : "Начать"}
                            </Link>
                        </div>
                    );
                })}
            </div>

            {courses.length === 0 && (
                <div className="learning-list__empty">Курсов пока нет</div>
            )}
        </div>
    );
}