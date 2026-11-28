export function renderDictionary(
    container,
    data
){

    const cards =
        data.entries || [];


    container.innerHTML = `

        <section class="dictionary-screen">

            <h1>
                Словарь
            </h1>


            <div class="dictionary-grid">

                ${
                    cards.map(card => `

                        <article class="dictionary-card">


                            ${
                                card.image
                                ?
                                `<img src="${card.image}">`
                                :
                                ""
                            }


                            <h2>
                                ${card.term}
                            </h2>


                            <p>
                                ${card.short}
                            </p>


                            <h3>
                                Силуэт
                            </h3>

                            <p>
                                ${card.visual.silhouette}
                            </p>


                            <h3>
                                Детали
                            </h3>

                            <ul>

                                ${
                                    card.visual.details
                                    .map(
                                        x=>`<li>${x}</li>`
                                    )
                                    .join("")
                                }

                            </ul>


                            <h3>
                                Влияние
                            </h3>


                            <ul>

                                ${
                                    card.effect_on_body
                                    .map(
                                        x=>`<li>${x}</li>`
                                    )
                                    .join("")
                                }

                            </ul>


                        </article>


                    `).join("")
                }


            </div>


        </section>

    `;

}