import { hairTypesCourse }
from "../content/fashion/hair-types/index.js";


import { clothingCourse }
from "../content/fashion/clothing/index.js";


export const trainingRegistry = {

    "hair-types":
    hairTypesCourse,


    "clothing":
    clothingCourse,

};


export function getTraining(topicId) {

    return trainingRegistry[topicId] || null;

}