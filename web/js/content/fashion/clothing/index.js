import {
    getDictionaryCards
}
from "./dictionary/index.js";


export const clothingCourse = {


    id: "clothing",

    title: "Одежда",


    startScreen: 1,


    dictionaryTitle:
        "Словарь одежды",


    dictionaryDescription:
        "Основные понятия одежды и силуэта.",


    dictionary:
        getDictionaryCards(),


    screens: [

        {
            id: 1,

            type: "info",

            data: {

                eyebrow:
                    "ОДЕЖДА",

                title:
                    "Одежда",

                lead:
                    "Изучение элементов одежды, силуэтов и деталей.",

                heading:
                    "Начало",

                text:
                    "В этом разделе изучаются основные понятия одежды."

            }

        }

    ],


    ui: {

        back:
            "Назад",

        next:
            "Дальше"

    }

};