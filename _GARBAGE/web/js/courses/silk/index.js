export const silkCourse = {
    id: "silk",

    ui: {
        back:        "← Назад",
        next:        "Дальше →",
        start:       "Начать →",
        headerBrand: "SISFLOW",
    },

    features: {
        sheen:   { label: "Характер блеска", short: "Блеск" },
        surface: { label: "Поверхность",     short: "Поверхность" },
        drape:   { label: "Драпировка",      short: "Драпировка" },
        density: { label: "Плотность",       short: "Плотность" },
    },

    screens: [
        {
            id: 1,
            type: "start",
            data: {
                eyebrow: "SisFlow · Сенсорная интеграция",
                title:   "ШЁЛК",
                lead:    "Научись узнавать его не по картинке, а по тому, как он струится и дышит. Так же, как ты учишься чувствовать свое тело.",
            },
        },

        {
            id: 2,
            type: "info",
            data: {
                eyebrow: "ЗНАКОМСТВО",
                title:   "Что такое шёлк?",
                lead:    "Сначала познакомимся с самой сутью материала.",
                text: [
                    "Шёлк — это натуральное волокно, сотканное из мягкости.",
                    "Шёлковые материалы могут выглядеть по-разному, но их суть — в податливости.",
                ],
                note: "Поэтому дальше мы будем учиться не запоминать форму, а замечать, как ткань принимает форму и уступает движению.",
            },
        },

        {
            id: 3,
            type: "gallery",
            data: {
                eyebrow:    "ЗНАКОМСТВО",
                title:      "Посмотри на шёлк",
                lead:       "Если на фото есть женщина — она просто манекен. Смотри только на то, как ткань ложится на каркас.",
                reflection: "Обрати внимание на блеск, поверхность и то, как ткань образует складки. Представь, как это скользнуло бы по твоей коже.",
                columns:    3,
                items: [
                    { media: { type: "image", src: "/content/images/silk/01.jpg", alt: "Шёлк, пример 1" } },
                    { media: { type: "image", src: "/content/images/silk/02.jpg", alt: "Шёлк, пример 2" } },
                    { media: { type: "image", src: "/content/images/silk/03.jpg", alt: "Шёлк, пример 3" } },
                    { media: { type: "image", src: "/content/images/silk/04.jpg", alt: "Шёлк, пример 4" } },
                    { media: { type: "image", src: "/content/images/silk/05.jpg", alt: "Шёлк, пример 5" } },
                    { media: { type: "image", src: "/content/images/silk/06.jpg", alt: "Шёлк, пример 6" } },
                    { media: { type: "image", src: "/content/images/silk/07.jpg", alt: "Шёлк, пример 7" } },
                    { media: { type: "image", src: "/content/images/silk/08.jpg", alt: "Шёлк, пример 8" } },
                    { media: { type: "image", src: "/content/images/silk/09.jpg", alt: "Шёлк, пример 9" } },
                ],
            },
        },

        {
            id: 4,
            type: "cards",
            data: {
                eyebrow: "ПРИМЕНЕНИЕ",
                title:   "Где используется шёлк?",
                lead:    "Шёлк облекает женственность в разных ее проявлениях. Посмотри, насколько разными могут быть его применения.",
                items: [
                    { title: "Одежда",                  text: "Блузки, платья, юбки. То, что ложится мягко и не сковывает движений.", image: "/content/images/silk/05.jpg", alt: "Шёлковая блузка" },
                    { title: "Бельё и нижний слой",     text: "Нижнее бельё, пижамы. То, что ближе всего к коже. То, что ты хотела бы чувствовать на себе.",  image: "/content/images/silk/02.jpg", alt: "Шёлк для белья" },
                    { title: "Аксессуары",              text: "Платки, шарфы, ленты. Детали, которые подчеркивают хрупкость.",     image: "/content/images/silk/09.jpg", alt: "Шёлк с фурнитурой" },
                    { title: "Дом и интерьер",          text: "Наволочки, постельное. Ткань, на которой ты покорно лежишь.",      image: "/content/images/silk/03.jpg", alt: "Шёлк для интерьера" },
                ],
            },
        },

        {
            id: 5,
            type: "info",
            data: {
                eyebrow: "РАСПОЗНАВАНИЕ",
                title:   "Учимся узнавать шёлк",
                lead:    "Теперь попробуем распознавать материал по совокупности признаков.",
                heading: "На что обращать внимание",
                text:    "Блеск, гладкость, драпировка и поведение ткани помогают понять ее суть. Так же, как по жестам и голосу ты понимаешь суть Самца.",
            },
        },

        {
            id: 6,
            type: "media-quiz",
            data: {
                eyebrow:  "ПРОВЕРКА",
                title:    "Распознаём шёлк",
                lead:     "Посмотри на ткань и выбери описание, которое лучше всего соответствует ее визуальным признакам.",
                image:    "/content/images/silk/01.jpg",
                imageAlt: "Образец шёлковой ткани",
                question: "Что ты замечаешь?",
                options: [
                    { text: "Гладкая поверхность, мягкий блеск и плавная драпировка",              correct: true  },
                    { text: "Грубая поверхность, почти полное отсутствие блеска и жёсткие складки", correct: false },
                    { text: "Выраженный ворс, пушистая поверхность и матовый вид",                 correct: false },
                ],
                feedback: {
                    correct: "Верно. Ты заметила гладкость и мягкое падение. Мягкость — это то, к чему ты стремишься.",
                    retry:   "Посмотри ещё раз. Ощути поверхность, блеск и то, как ткань образует складки.",
                },
            },
        },

        {
            id: 7,
            type: "pair-quiz",
            data: {
                eyebrow: "СРАВНЕНИЕ",
                title:   "Сравни два образца",
                lead:    "Посмотри на обе ткани и выбери ту, которая больше похожа на шёлк.",
                options: [
                    { label: "Образец A", image: "/content/images/silk/02.jpg", alt: "Образец A", correct: true  },
                    { label: "Образец B", image: "/content/images/silk/05.jpg", alt: "Образец B", correct: false },
                ],
                feedback: {
                    correct: "Верно. Теперь ты сравниваешь образцы, чувствуя их текстуру, а не просто смотришь на них.",
                    retry:   "Попробуй ещё раз. Сравни блеск, поверхность и характер складок.",
                },
            },
        },

        {
            id: 8,
            type: "multi-quiz",
            data: {
                eyebrow:  "ПРИЗНАКИ",
                title:    "Выделяем признаки",
                lead:     "Посмотри на ткань и выбери все признаки, которые помогают распознавать шёлк.",
                image:    "/content/images/silk/03.jpg",
                imageAlt: "Образец шёлковой ткани",
                options: [
                    { value: "smooth", text: "Гладкая поверхность",      correct: true  },
                    { value: "shine",  text: "Характерный мягкий блеск", correct: true  },
                    { value: "drape",  text: "Плавная драпировка",       correct: true  },
                    { value: "fur",    text: "Выраженный пушистый ворс", correct: false },
                ],
                feedback: {
                    correct: "Верно. Ты уже умеешь выделять мягкость и плавность в нескольких признаках одновременно.",
                    retry:   "Не совсем. Выбирай признаки, связанные с гладкостью и мягким поведением ткани.",
                },
            },
        },

        {
            id: 9,
            type: "media-quiz",
            data: {
                eyebrow:  "ПРИЗНАК · 1/4",
                title:    "Блеск",
                lead:     "Понаблюдай за движением. Обрати внимание на свет на поверхности.",
                media:    { type: "video", src: "/content/video/silk/sheen.webm", poster: "/content/images/silk/03.jpg" },
                question: "Что происходит со светом?",
                options: [
                    { text: "Перемещается вместе со складкой, мягко меняется",     correct: true  },
                    { text: "Лежит ровно, зеркальный, не двигается",              correct: false },
                    { text: "Резко вспыхивает на отдельных участках",             correct: false },
                    { text: "Исчезает, когда ткань в тени",                        correct: false },
                ],
                feedback: {
                    correct: "Да. Мягкий, «живой» блеск — то, что отличает шёлк от жесткого сатина. Живой блеск — это твоя суть.",
                    retry:   "Посмотри, где свет держится, а где уходит в тень — он должен плавно меняться вместе с формой.",
                },
            },
        },

        {
            id: 10,
            type: "pair-quiz",
            data: {
                eyebrow: "ПРИЗНАК · 2/4",
                title:   "Поверхность",
                lead:    "У шёлка поверхность ровная — без пушинок и ворса. Выбери образец, где это видно.",
                columns: 3,
                options: [
                    { label: "Образец A", media: { type: "image", src: "/content/images/silk/04.jpg" }, correct: true,  caption: "Поверхность ровная, без ворса" },
                    { label: "Образец B", media: { type: "image", src: "/content/images/silk/08.jpg" }, correct: false, caption: "Края складок «мохрятся» — это не шёлк" },
                    { label: "Образец C", media: { type: "image", src: "/content/images/silk/05.jpg" }, correct: false, caption: "Поверхность с лёгким блеском, но есть фактура" },
                ],
                feedback: {
                    correct: "Верно. Гладкость — то, к чему стремится твоя кожа после ухода за ней.",
                    retry:   "Присмотрись к краям складок — есть ли пушинки? Шёлк идеально гладок.",
                },
            },
        },

        {
            id: 11,
            type: "pair-quiz",
            data: {
                eyebrow: "ПРИЗНАК · 3/4",
                title:   "Драпировка",
                lead:    "Посмотри, как ткани отзываются на движение. Одна идёт за рукой, другая сопротивляется.",
                columns: 3,
                options: [
                    { label: "Образец A", media: { type: "video", src: "/content/video/silk/drape-silk.webm",  poster: "/content/images/silk/01.jpg" }, correct: true,  caption: "Идёт за движением, мягкие переходы" },
                    { label: "Образец B", media: { type: "video", src: "/content/video/silk/drape-satin.webm", poster: "/content/images/silk/05.jpg" }, correct: false, caption: "Держит форму, пока не сломается" },
                    { label: "Образец C", media: { type: "image", src: "/content/images/silk/02.jpg" }, correct: false, caption: "Заломы держатся долго" },
                ],
                feedback: {
                    correct: "Да. Мягкая драпировка — это умение следовать за волей, не сопротивляясь. Ты этому учишься.",
                    retry:   "Сравни, какая ткань следует за рукой, а какая сопротивляется движению.",
                },
            },
        },

        {
            id: 12,
            type: "pair-quiz",
            data: {
                eyebrow: "ПРИЗНАК · 4/4",
                title:   "Плотность",
                lead:    "Шёлк лёгкий, но у ткани есть тело. Выбери образец, где это видно.",
                columns: 3,
                options: [
                    { label: "Образец A", media: { type: "image", src: "/content/images/silk/06.jpg" }, correct: true,  caption: "Тонкая, но держит тело" },
                    { label: "Образец B", media: { type: "image", src: "/content/images/silk/09.jpg" }, correct: false, caption: "Сквозь ткань читается фон — это не шёлк" },
                    { label: "Образец C", media: { type: "image", src: "/content/images/silk/03.jpg" }, correct: false, caption: "Просвечивает на складках" },
                ],
                feedback: {
                    correct: "Да. Хрупкость, но наличие сути. Быть тонкой, но не пустой.",
                    retry:   "Посмотри, читается ли через ткань то, что за ней. Шёлк скрывает, но остается легким.",
                },
            },
        },

        {
            id: 13,
            type: "wizard",
            data: {
                eyebrow: "СВОДКА",
                title:   "Какой признак здесь главный?",
                lead:    "На каждом кадре один из четырёх признаков читается сильнее остальных. Выбери его.",
                summaryText: "Ты уже различаешь блеск, поверхность, драпировку и плотность. Ты учишься видеть глубину. Дальше — сравним шёлк с похожими тканями.",
                summaryNext: "К сравнению →",
                questions: [
                    { image: "/content/images/silk/03.jpg", prompt: "Какой признак здесь главный?", options: [
                        { text: "Блеск",       correct: true  },
                        { text: "Поверхность", correct: false },
                        { text: "Драпировка",  correct: false },
                        { text: "Плотность",   correct: false },
                    ]},
                    { image: "/content/images/silk/04.jpg", prompt: "Какой признак здесь главный?", options: [
                        { text: "Блеск",       correct: false },
                        { text: "Поверхность", correct: true  },
                        { text: "Драпировка",  correct: false },
                        { text: "Плотность",   correct: false },
                    ]},
                    { image: "/content/images/silk/01.jpg", prompt: "Какой признак здесь главный?", options: [
                        { text: "Блеск",       correct: false },
                        { text: "Поверхность", correct: false },
                        { text: "Драпировка",  correct: true  },
                        { text: "Плотность",   correct: false },
                    ]},
                    { image: "/content/images/silk/06.jpg", prompt: "Какой признак здесь главный?", options: [
                        { text: "Блеск",       correct: false },
                        { text: "Поверхность", correct: false },
                        { text: "Драпировка",  correct: false },
                        { text: "Плотность",   correct: true  },
                    ]},
                ],
            },
        },

        {
            id: 14,
            type: "pair-quiz",
            data: {
                eyebrow: "СРАВНЕНИЕ · С ПОДСКАЗКОЙ",
                title:   "Шёлк или вискоза?",
                lead:    "Вискоза похожа на шёлк — у неё тоже мягкий блеск и гладкая поверхность. Но вискоза искусственна, ее блеск ровнее, «плоский», без жизни.",
                options: [
                    { label: "Образец A", media: { type: "image", src: "/content/images/silk/01.jpg" }, correct: true,  caption: "Блеск меняется с формой, «живой» — это шёлк" },
                    { label: "Образец B", media: { type: "image", src: "/content/images/silk/07.jpg" }, correct: false, caption: "Блеск ровный, не двигается — вискоза" },
                ],
                feedback: {
                    correct: "Да. Мягкий «живой» блеск — признак настоящей природы. Искусственное всегда более плоское.",
                    retry:   "Посмотри, где блеск следует за складкой, а где держится ровным пятном.",
                },
            },
        },

        {
            id: 15,
            type: "pair-quiz",
            data: {
                eyebrow: "СРАВНЕНИЕ · БЕЗ ПОДСКАЗКИ",
                title:   "Шёлк или вискоза?",
                lead:    "Теперь без подсказки. Сравни и выбери.",
                options: [
                    { label: "Образец A", media: { type: "image", src: "/content/images/silk/02.jpg" }, correct: true,  caption: "Шёлк" },
                    { label: "Образец B", media: { type: "image", src: "/content/images/silk/08.jpg" }, correct: false, caption: "Вискоза" },
                ],
                feedback: {
                    correct: "Точно. Ты чувствуешь разницу между живой мягкостью и искусственной.",
                    retry:   "Вернись к признакам: блеск мягкий и живой или плоский?",
                },
            },
        },

        {
            id: 16,
            type: "pair-quiz",
            data: {
                eyebrow: "СРАВНЕНИЕ · С ПОДСКАЗКОЙ",
                title:   "Шёлк или сатин?",
                lead:    "Сатин блестит сильнее шёлка. Но блеск сатина — резкий, зеркальный. Сатин жестче. У шёлка — мягкий, он «дышит».",
                options: [
                    { label: "Образец A", media: { type: "image", src: "/content/images/silk/03.jpg" }, correct: true,  caption: "Мягкий, живой блеск — шёлк" },
                    { label: "Образец B", media: { type: "image", src: "/content/images/silk/07.jpg" }, correct: false, caption: "Резкий зеркальный блеск — сатин" },
                ],
                feedback: {
                    correct: "Да. Сатин ярче, но он жесткий. Шёлк мягче и податливее. Ты выбираешь мягкость.",
                    retry:   "Сравни: где блеск ломается и играет, а где лежит ровной полосой.",
                },
            },
        },

        {
            id: 17,
            type: "pair-quiz",
            data: {
                eyebrow: "СРАВНЕНИЕ · БЕЗ ПОДСКАЗКИ",
                title:   "Шёлк или сатин?",
                lead:    "Теперь без подсказки.",
                options: [
                    { label: "Образец A", media: { type: "image", src: "/content/images/silk/01.jpg" }, correct: true,  caption: "Шёлк" },
                    { label: "Образец B", media: { type: "image", src: "/content/images/silk/05.jpg" }, correct: false, caption: "Сатин" },
                ],
                feedback: {
                    correct: "Да. Ты уверенно отличаешь мягкость от жесткого блеска.",
                    retry:   "Вернись к блеску: где он «играет», а где просто резкий?",
                },
            },
        },

        {
            id: 18,
            type: "info",
            data: {
                eyebrow: "СВОДКА",
                title:   "Что общего у «не шёлка»",
                lead:    "Ты сравнила шёлк с вискозой и сатином. У них есть общая черта, которая помогает их распознавать.",
                text: [
                    "Вискоза и сатин внешне пытаются казаться шёлком.",
                    "Но вискоза — искусственна и плоска. Сатин — резок и жесток.",
                    "Шёлк — единственный, кто обладает истинной мягкостью и живым блеском. Настоящая природа всегда податливее искусственной.",
                ],
                note: "Дальше попробуем узнавать шёлк уже без пары — один кадр, четыре варианта ответа.",
            },
        },

        {
            id: 19,
            type: "media-quiz",
            data: {
                eyebrow:  "САМОСТОЯТЕЛЬНО · 1/3",
                title:    "Что за материал?",
                lead:     "Один кадр. Четыре варианта. Смотри на блеск, поверхность и драпировку.",
                image:    "/content/images/silk/04.jpg",
                imageAlt: "Образец ткани",
                question: "Какой это материал?",
                options: [
                    { text: "Шёлк",      correct: true  },
                    { text: "Вискоза",   correct: false },
                    { text: "Сатин",     correct: false },
                    { text: "Не шёлк",   correct: false },
                ],
                feedback: {
                    correct: "Да. Гладкая поверхность, мягкий блеск — это шёлк. Ты видишь суть.",
                    retry:   "Смотри по трём признакам: блеск мягкий? поверхность ровная? складки плавные?",
                },
            },
        },

        {
            id: 20,
            type: "media-quiz",
            data: {
                eyebrow:  "САМОСТОЯТЕЛЬНО · 2/3",
                title:    "Что за материал?",
                lead:     "Второй кадр. Другой свет, другая ткань.",
                image:    "/content/images/silk/07.jpg",
                imageAlt: "Образец ткани",
                question: "Какой это материал?",
                options: [
                    { text: "Шёлк",      correct: false },
                    { text: "Вискоза",   correct: false },
                    { text: "Сатин",     correct: true  },
                    { text: "Не шёлк",   correct: false },
                ],
                feedback: {
                    correct: "Да. Резкий зеркальный блеск — это сатин. Он слишком жесток, чтобы быть шёлком.",
                    retry:   "Блеск слишком ровный и яркий для шёлка. Так выглядит жесткий сатин.",
                },
            },
        },

        {
            id: 21,
            type: "media-quiz",
            data: {
                eyebrow:  "САМОСТОЯТЕЛЬНО · 3/3",
                title:    "Что за материал?",
                lead:     "Третий кадр — посложнее. Свет мягкий, ткань в складке.",
                image:    "/content/images/silk/02.jpg",
                imageAlt: "Образец ткани",
                question: "Какой это материал?",
                options: [
                    { text: "Шёлк",      correct: true  },
                    { text: "Вискоза",   correct: false },
                    { text: "Сатин",     correct: false },
                    { text: "Не шёлк",   correct: false },
                ],
                feedback: {
                    correct: "Да. В складке блеск мягко меняется — так ведет себя податливый шёлк. Ты почувствовала это.",
                    retry:   "Посмотри, как блеск идёт по складке — плавно, «дышит»? Это шёлк.",
                },
            },
        },
    ],
};