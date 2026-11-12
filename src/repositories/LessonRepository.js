export async function getLesson(id) {

    const response = await fetch(
        `/api/v1/lessons/${id}`
    );

    if (!response.ok) {

        throw new Error(
            `Lesson not found: ${id}`
        );

    }

    return await response.json();
}