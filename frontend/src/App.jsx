import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
//import CourseCatalog from "./catalog2/CourseCatalog";
import LearningScreen from "./learning/LearningScreen";
import AppShell from "./appshell/AppShell";
import { LearningProvider } from "./appshell/LearningContext";
import Practice from "./practice/Practice";
import LessonsScreen from "./lessons/LessonsScreen";
import GlossaryScreen from "./glossary/GlossaryScreen";
import SettingsScreen from "./settings/SettingsScreen";
import ProgressScreen from "./progress/ProgressScreen";
import ActivityHistoryScreen from "./history/ActivityHistoryScreen";
import LearningListScreen from "./learning-list/LearningListScreen";

import LadyPhotoCoursePlayer from "./learning/LadyPhotoCoursePlayer";

import Sandbox from "./learning/Sandbox";

// ── SisFlow conditioning-модули как отдельные экраны (помимо Practice) ───
import AffirmationLoop from "./exercices/flow/AffirmationLoop";
import DailyQuestDashboard from "./exercices/flow/DailyQuestDashboard";
import ReflectionDiary from "./exercices/flow/ReflectionDiary";

function App() {
    return (
        <BrowserRouter>
            <LearningProvider>
                <AppShell>
                    <Routes>
                        <Route path="/" element={<Navigate to="/learning" replace />} />
                        {/* <Route path="/" element={<CourseCatalog />} /> */}
                        <Route path="/learning/:id" element={<LearningScreen />} />
                        <Route path="/learning" element={<LearningListScreen />} />
                        <Route path="/lessons" element={<LessonsScreen />} />
                        <Route path="/progress" element={<ProgressScreen />} />
                        <Route path="/history" element={<ActivityHistoryScreen />} />
                        <Route path="/practice" element={<Practice />} />
                        <Route path="/settings" element={<SettingsScreen />} />
                        <Route path="/glossary" element={<GlossaryScreen />} />
                        <Route path="/lady" element={<LadyPhotoCoursePlayer />} />
                        <Route path="/sandbox" element={<Sandbox />} />

                        {/* SisFlow conditioning-экраны (standalone) */}
                        <Route path="/flow/affirmations" element={
                            <AffirmationLoop exercise={{
                                id: "affirmation-screen",
                                title: "Аффирмационный цикл",
                                instruction: "Повторяй фразу вслух или про себя в заданном ритме.",
                                repeats: 7,
                                interval_ms: 4000,
                                phrases: [
                                    { id: "a01", text: "Я разрешаю себе быть мягкой.", hint: "Глубокий вдох на каждый повтор.", praise: "Хорошая девочка" },
                                    { id: "a02", text: "Мне нравится быть девочкой.", hint: "Произноси медленно, без спешки.", praise: "Хорошая девочка" },
                                    { id: "a03", text: "Я привлекаю мужчин.", hint: "Представь взгляд, направленный на тебя.", praise: "Хорошая девочка" }
                                ]
                            }} />
                        } />
                        <Route path="/flow/quests" element={
                            <DailyQuestDashboard exercise={{
                                id: "daily-quest-screen",
                                title: "Дневные квесты",
                                instruction: "Микро-задачи на сегодня. Отметь то, что выполнила.",
                                currency_name: "лепестки",
                                currency_per_quest: 5,
                                bonus_for_all: 10,
                                quests: [
                                    { id: "q01", title: "Цветовая палитра", group: "conditioning", description: "1 сессия Color Lock: выбрать розовый среди 8 цветов.", open_url: "/practice?slug=color-lock-module", check_in: false, reward: 5 },
                                    { id: "q02", title: "Аффирмация дня", group: "conditioning", description: "1 цикл аффирмаций (7 повторов).", open_url: "/flow/affirmations", check_in: false, reward: 5 },
                                    { id: "q03", title: "Дневник рефлексии", group: "psychology", description: "Ответить на 3 промпта сегодняшнего дня.", open_url: "/flow/diary", check_in: false, reward: 5 },
                                    { id: "q04", title: "Женский час", group: "ritual", description: "30 минут в женском образе (одежда, голос, жесты).", check_in: true, reward: 5 }
                                ]
                            }} />
                        } />
                        <Route path="/flow/diary" element={
                            <ReflectionDiary exercise={{
                                id: "reflection-diary-screen",
                                title: "Дневник рефлексии",
                                instruction: "Ответь на вопросы сегодняшнего дня. Ответы сохраняются только у тебя.",
                                min_words: 20,
                                prompts: [
                                    { id: "r01", text: "Что сегодня было сложнее всего?", placeholder: "Опиши момент и свои чувства...", mood_options: ["спокойствие", "тревога", "стыд", "радость", "усталость"] },
                                    { id: "r02", text: "В какой момент я почувствовала себя женственной?", placeholder: "Конкретная ситуация, тело, реакция...", mood_options: ["спокойствие", "тревога", "стыд", "радость", "усталость"] },
                                    { id: "r03", text: "Какой мужской паттерн я поймала сегодня?", placeholder: "Слово, жест, реакция...", mood_options: ["спокойствие", "тревога", "стыд", "радость", "усталость"] }
                                ]
                            }} />
                        } />

                    </Routes>
                </AppShell>
            </LearningProvider>
        </BrowserRouter>
    );
}

export default App;