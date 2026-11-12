import {
  getOrCreateSessionId,
  getOrCreateActivitySessionId,
  touchActivitySession,
  beginNewActivitySession,
} from "./session";

let queue = [];
let flushInFlightPromise = null;
let activityStartPromise = null;
let activityStartSessionId = null;
const activitySessionPromises = new Map();
let lastTrackedPage = null;
let telemetryContext = {};

// LearningScreen sets the active course synchronously so every child exercise
// event carries a stable report scope, including PhotoSingleChoice events.
export function setTelemetryContext(context = {}) {
  telemetryContext = { ...context };
}

const APP_OPENED_KEY = "sisflow_app_opened";
const LAST_PAGE_KEY = "sisflow_last_tracked_page";

function enqueue(sessionId, eventType, taskId, payload) {
  queue.push({
    session_id: sessionId,
    task_id: taskId || null,
    event_type: eventType,
    payload: payload || {},
  });
  if (queue.length >= 10) void flush().catch(() => {});
}

// Legacy exercise telemetry remains attached to the long-lived learning session.
export function trackEvent(eventType, taskId, payload = {}) {
  enqueue(getOrCreateSessionId(), eventType, taskId, payload);
}

export function trackActivityEvent(eventType, payload = {}) {
  let activitySessionId;
  const hiddenAt = Number(sessionStorage.getItem("sisflow_tab_hidden_at") || 0);
  const longReturn = eventType === "app_visible" && hiddenAt > 0 && Date.now() - hiddenAt >= 5 * 60 * 1000;
  if (longReturn) {
    activitySessionId = beginNewActivitySession();
  } else {
    activitySessionId = touchActivitySession();
  }
  if (eventType === "app_hidden") {
    sessionStorage.setItem("sisflow_tab_hidden_at", String(Date.now()));
  } else if (eventType === "app_visible") {
    sessionStorage.removeItem("sisflow_tab_hidden_at");
  }
  const now = new Date().toISOString();
  void ensureActivitySessionExists(activitySessionId).catch((error) => {
    console.error("Activity session ensure failed:", error);
  });

  // If the tab returned after the inactivity threshold, the new activity
  // session receives its own app_opened event before the triggering event.
  if (eventType === "app_opened") {
    sessionStorage.setItem(APP_OPENED_KEY, activitySessionId);
  } else if (sessionStorage.getItem(APP_OPENED_KEY) !== activitySessionId) {
    enqueue(activitySessionId, "app_opened", null, {
      page: window.location.pathname,
      source: "frontend",
      user_id: "local-user",
      activity_session_id: activitySessionId,
      occurred_at: now,
      context: { page: window.location.pathname },
    });
    sessionStorage.setItem(APP_OPENED_KEY, activitySessionId);
  }

  const courseId = payload.course_id ?? payload.courseId ?? telemetryContext.course_id ?? null;
  enqueue(activitySessionId, eventType, payload.task_id ?? payload.taskId ?? null, {
    ...payload,
    ...(courseId ? { course_id: courseId } : {}),
    source: "frontend",
    user_id: "local-user",
    activity_session_id: activitySessionId,
    occurred_at: now,
    context: {
      page: window.location.pathname,
      ...(courseId ? { course_id: courseId } : {}),
      ...(payload.context || {}),
    },
  });
}

async function ensureActivitySessionExists(activitySessionId) {
  if (activitySessionPromises.has(activitySessionId)) {
    return activitySessionPromises.get(activitySessionId);
  }
  const createdKey = `sisflow_activity_created_${activitySessionId}`;
  if (sessionStorage.getItem(createdKey) === "1") return activitySessionId;

  const promise = (async () => {
    const response = await fetch("/api/v1/activity-sessions", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ session_id: activitySessionId, user_id: "local-user" }),
    });
    if (!response.ok) {
      throw new Error(`Activity session creation failed: HTTP ${response.status}`);
    }
    sessionStorage.setItem(createdKey, "1");
    return activitySessionId;
  })().catch((error) => {
    activitySessionPromises.delete(activitySessionId);
    throw error;
  });
  activitySessionPromises.set(activitySessionId, promise);
  return promise;
}

export async function startActivitySession() {
  const activitySessionId = getOrCreateActivitySessionId();
  if (activityStartPromise && activityStartSessionId === activitySessionId) {
    return activityStartPromise;
  }
  activityStartSessionId = activitySessionId;
  activityStartPromise = (async () => {
    await ensureActivitySessionExists(activitySessionId);
    if (sessionStorage.getItem(APP_OPENED_KEY) !== activitySessionId) {
      trackActivityEvent("app_opened", { page: window.location.pathname });
    }
    return activitySessionId;
  })().catch((error) => {
    if (activityStartSessionId === activitySessionId) {
      activityStartPromise = null;
      activityStartSessionId = null;
    }
    console.error("Activity session start failed:", error);
    throw error;
  });
  return activityStartPromise;
}

export function trackPageOpened(pathname, search = "") {
  const currentPage = `${pathname}${search}`;
  if (lastTrackedPage === currentPage) return;
  lastTrackedPage = currentPage;

  const previousPage = sessionStorage.getItem(LAST_PAGE_KEY);
  let eventType = "page_opened";
  if (previousPage) eventType = previousPage === currentPage ? "page_reloaded" : "page_navigation";

  trackActivityEvent(eventType, {
    page: pathname,
    query: search,
    previous_page: previousPage || null,
    title: document.title,
  });
  sessionStorage.setItem(LAST_PAGE_KEY, currentPage);
}

export function trackActivityLifecycle() {
  const onVisibilityChange = () => {
    if (document.visibilityState === "hidden") {
      trackActivityEvent("app_hidden", { reason: "visibilitychange" });
    } else {
      trackActivityEvent("app_visible", { reason: "visibilitychange" });
    }
  };
  document.addEventListener("visibilitychange", onVisibilityChange);
  return () => document.removeEventListener("visibilitychange", onVisibilityChange);
}

export async function flush() {
  if (flushInFlightPromise) {
    await flushInFlightPromise;
    if (queue.length > 0) return flush();
    return;
  }
  if (queue.length === 0) return;

  const batchSize = queue.length;
  const dataToSend = queue.slice(0, batchSize);
  flushInFlightPromise = (async () => {
    try {
      const activitySessionIds = [...new Set(dataToSend
        .map((event) => event.payload?.activity_session_id)
        .filter(Boolean))];
      await Promise.all(activitySessionIds.map(ensureActivitySessionExists));
      const response = await fetch("/api/v1/telemetry/batch", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ events: dataToSend }),
        keepalive: true,
      });
      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${await response.text()}`);
      }
      queue.splice(0, batchSize);
    } catch (err) {
      console.error("Telemetry flush error; batch retained for retry:", err);
      throw err;
    }
  })();
  try {
    await flushInFlightPromise;
  } finally {
    flushInFlightPromise = null;
  }
}

// Report generation calls this to guarantee queued client metrics have reached
// the same activity session before the backend reads its telemetry rows.
export async function flushActivityTelemetry() {
  await flush();
}

setInterval(() => { void flush().catch(() => {}); }, 10000);
window.addEventListener("beforeunload", () => { void flush().catch(() => {}); });
window.addEventListener("pagehide", () => { void flush().catch(() => {}); });
