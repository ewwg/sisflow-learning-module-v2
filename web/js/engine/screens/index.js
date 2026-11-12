import { renderStart }     from "./start.js";
import { renderInfo }      from "./info.js";
import { renderGallery }   from "./gallery.js";
import { renderCards }     from "./cards.js";
import { renderMediaQuiz } from "./media-quiz.js";
import { renderPairQuiz }  from "./pair-quiz.js";
import { renderMultiQuiz } from "./multi-quiz.js";
import { renderWizard }    from "./wizard.js";
import { renderCourseList } from "./course-list.js";
import { renderDictionary } from "./dictionary.js";

export const SCREEN_TYPES = {
    start: renderStart,
    info: renderInfo,
    gallery: renderGallery,
    cards: renderCards,
    "media-quiz": renderMediaQuiz,
    "pair-quiz": renderPairQuiz,
    "multi-quiz": renderMultiQuiz,
    wizard: renderWizard,
    dictionary: renderDictionary,
};