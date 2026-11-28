import { courseCatalog } from "./courses/catalog.js";
import { getTraining } from "./courses/registry.js";

import { setCourse } from "./engine/course.js";
import { goToScreen } from "./engine/router.js";

import { renderCourseList } from "./engine/screens/course-list.js";
import { SCREEN_TYPES } from "./engine/screens/index.js";


const container = document.getElementById(
    "screen-container"
);

const dictionaryButton =
    document.getElementById("dictionary-button");


let currentTraining = null;
let screenBeforeDictionary = null;


function startTraining(training) {

    currentTraining = training;

    setCourse(training);

    updateDictionaryButton();

    goToScreen(training.startScreen);
}


function updateDictionaryButton() {

    if (!dictionaryButton) {
        return;
    }

    const hasDictionary =
        currentTraining &&
        Array.isArray(currentTraining.dictionary) &&
        currentTraining.dictionary.length > 0;

    dictionaryButton.hidden = !hasDictionary;
}


function openDictionary() {

    if (!currentTraining) {
        return;
    }

    if (
        !Array.isArray(currentTraining.dictionary) ||
        currentTraining.dictionary.length === 0
    ) {
        return;
    }

    const counter =
        document.getElementById(
            "screen-counter"
        );

    const currentScreen =
        Number(
            counter?.textContent
                ?.split("/")[0]
                ?.trim()
        );

    if (
        Number.isFinite(currentScreen) &&
        currentScreen > 0
    ) {
        screenBeforeDictionary = currentScreen;
    }

    container.innerHTML = "";

    SCREEN_TYPES.dictionary(
        container,
        {
            title:
                currentTraining.dictionaryTitle ||
                "Словарь",

            description:
                currentTraining.dictionaryDescription ||
                "Фотографии и краткие описания.",

            entries:
                currentTraining.dictionary,
        },
        currentTraining,
        {
            dictionary: true,
            back: screenBeforeDictionary,
        }
    );

    if (counter) {
        counter.textContent = "Словарь";
    }

    document.documentElement.style.setProperty(
        "--progress",
        "0%"
    );

    window.scrollTo({
        top: 0,
        behavior: "auto",
    });
}


function closeDictionary() {

    if (!currentTraining) {
        return;
    }

    const screen =
        screenBeforeDictionary;

    screenBeforeDictionary = null;

    if (
        screen === null ||
        screen === undefined
    ) {
        goToScreen(
            currentTraining.startScreen
        );

        return;
    }

    goToScreen(screen);
}


if (dictionaryButton) {

    dictionaryButton.addEventListener(
        "click",
        openDictionary
    );

}


window.addEventListener(
    "sisflow:dictionary-back",
    closeDictionary
);


renderCourseList(
    container,
    courseCatalog,
    getTraining,
    startTraining
);