import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import "./catalog.css";

export default function CourseCatalog() {
    const [courses, setCourses] = useState([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState(null);

    useEffect(() => {
        let cancelled = false;

        async function load() {
            try {
                const response = await fetch("/api/v1/courses");
                if (!response.ok) {
                    throw new Error(`HTTP ${response.status}`);
                }
                const data = await response.json();
                if (cancelled) return;
                setCourses(data.courses ?? []);
            } catch (err) {
                if (cancelled) return;
                setError(
                    err instanceof Error ? err.message : "Не удалось загрузить"
                );
            } finally {
                if (!cancelled) setLoading(false);
            }
        }

        load();
        return () => {
            cancelled = true;
        };
    }, []);

    if (loading) {
        return (
            <main className="catalog-page">
                <div className="catalog-page__loading">Загрузка…</div>
            </main>
        );
    }

    if (error) {
        return (
            <main className="catalog-page">
                <div className="catalog-page__error">{error}</div>
            </main>
        );
    }

    return (
        <main className="catalog-page">
            <div className="catalog-page__inner">
                <header className="catalog-header">
                    <h1>Курсы</h1>
                    <p>Выбери, что изучать дальше.</p>
                </header>

                {courses.length === 0 && (
                    <div className="catalog-empty">Курсов пока нет.</div>
                )}

                <ul className="catalog-list">
                    {courses.map((c) => (
                        <li key={c.id}>
                            <Link
                                to={`/learning/${encodeURIComponent(c.id)}`}
                                className="catalog-card"
                            >
                                <div className="catalog-card__body">
                                    <h2>{c.title}</h2>
                                    {c.description && (
                                        <p>{c.description}</p>
                                    )}
                                    <div className="catalog-card__meta">
                                        <span>{c.units} экранов</span>
                                    </div>
                                </div>
                                <div className="catalog-card__arrow">→</div>
                            </Link>
                        </li>
                    ))}
                </ul>
            </div>
        </main>
    );
}