export function media(m, options = {}) {
    if (!m) return "";

    if (m.type === "video") {
        const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
        const cls = options.class ? `class="${options.class}"` : "";
        const poster = m.poster || "";

        // Если видео не загрузилось — показываем постер как <img>
        const onerror = poster
            ? `onerror="this.replaceWith(Object.assign(document.createElement('img'),{src:'${poster}',alt:''}))"`
            : "";

        return `
            <video
                src="${m.src}"
                poster="${poster}"
                ${reduceMotion ? "controls" : "autoplay muted loop"}
                playsinline
                preload="metadata"
                ${cls}
                ${onerror}
            ></video>
        `;
    }

    return `
        <img
            src="${m.src}"
            alt="${m.alt || ""}"
            loading="lazy"
            ${options.class ? `class="${options.class}"` : ""}
        >
    `;
}