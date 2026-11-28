import { state } from "../state.js";
import { getCourse } from "./course.js";
import { SCREEN_TYPES } from "./screens/index.js";

export function goToScreen(id) {
    const course = getCourse();
    const index  = course.screens.findIndex(s => s.id === Number(id));

    if (index === -1) {
        console.error(`Screen ${id} not found in course "${course.id}"`);
        return;
    }

    const screen = course.screens[index];

    const meta = {
        prev: index > 0 ? course.screens[index - 1].id : null,
        next: index < course.screens.length - 1 ? course.screens[index + 1].id : null,
    };

    state.currentScreen = screen.id;
    state.totalScreens  = course.screens.length;

    const container = document.getElementById("screen-container");
    container.innerHTML = "";

    try {
        SCREEN_TYPES[screen.type](container, screen.data, course, meta);
    } catch (error) {
        console.error(`Error rendering screen ${screen.id}:`, error);
        container.innerHTML = `
            <div style="padding:40px;color:#292522;font-family:system-ui;">
                <h2>Ошибка экрана</h2>
                <p>Тип: <code>${screen.type}</code>, id: ${screen.id}</p>
                <pre style="white-space:pre-wrap;color:#a33;">${error.message}</pre>
            </div>
        `;
        return;
    }

    updateScreenCounter();
    window.scrollTo({ top: 0, behavior: "auto" });
}

function updateScreenCounter() {
    const counter = document.getElementById("screen-counter");
    if (counter) {
        counter.textContent = `${state.currentScreen} / ${state.totalScreens}`;
    }

    const pct = (state.currentScreen / state.totalScreens) * 100;
    document.documentElement.style.setProperty("--progress", pct + "%");
}