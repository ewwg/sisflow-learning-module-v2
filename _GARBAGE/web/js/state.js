import { silkCourse } from "./courses/silk/index.js";

export const state = {
    courseId: silkCourse.id,

    currentScreen: 1,

    totalScreens: Object.keys(silkCourse.screens).length,

    selectedGalleryItems: [],

    sessionId: null,
};