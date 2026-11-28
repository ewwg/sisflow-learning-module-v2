import { figaroContent } from "./figaro.js";
import { hairTypesDictionary } from "./dictionary/index.js";


export const hairTypesCourse = {

    id: "hair-types",

    startScreen: 101,

    ui: figaroContent.ui,

    screens: figaroContent.screens,

    dictionary: hairTypesDictionary,

    dictionaryTitle: "Типы волос",

    dictionaryDescription:
        "Фотографии и краткие описания основных типов волос.",
};