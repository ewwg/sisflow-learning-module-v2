export const figaroContent = {
    "id": "figaro",
    "ui": {
        "back": "← Назад",
        "next": "Дальше →",
        "start": "Начать →",
        "headerBrand": "SISFLOW"
    },
    "screens": [
        {
            "id": 101,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/001.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Кудрявые",
                        "correct": true
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Косы",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 385,
                "original_class_id": 2,
                "original_label": "curly",
                "mask_coverage": 0.42484652158535413
            }
        },
        {
            "id": 102,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/002.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": true
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Косы",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Очень кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 500,
                "original_class_id": 3,
                "original_label": "kinky",
                "mask_coverage": 0.4646900953890673
            }
        },
        {
            "id": 103,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/003.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Косы",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Прямые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 145,
                "original_class_id": 0,
                "original_label": "straight",
                "mask_coverage": 0.280875
            }
        },
        {
            "id": 104,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/004.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Волнистые",
                        "correct": true
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Волнистые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 209,
                "original_class_id": 1,
                "original_label": "wavy",
                "mask_coverage": 0.2857903501311473
            }
        },
        {
            "id": 105,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/005.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Косы",
                        "correct": true
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Косы».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 641,
                "original_class_id": 4,
                "original_label": "braids",
                "mask_coverage": 0.22678530259365995
            }
        },
        {
            "id": 106,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/006.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": true
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Прямые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 106,
                "original_class_id": 0,
                "original_label": "straight",
                "mask_coverage": 0.41301395233979504
            }
        },
        {
            "id": 107,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/007.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Косы",
                        "correct": true
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Косы».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 738,
                "original_class_id": 4,
                "original_label": "braids",
                "mask_coverage": 0.28207107969298695
            }
        },
        {
            "id": 108,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/008.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Дреды",
                        "correct": true
                    },
                    {
                        "text": "Косы",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Дреды».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 810,
                "original_class_id": 5,
                "original_label": "dreadlocks",
                "mask_coverage": 0.43324295010845987
            }
        },
        {
            "id": 109,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/009.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Косы",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": true
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Прямые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 118,
                "original_class_id": 0,
                "original_label": "straight",
                "mask_coverage": 0.3915955952030847
            }
        },
        {
            "id": 110,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/010.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": true
                    },
                    {
                        "text": "Косы",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Очень кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 502,
                "original_class_id": 3,
                "original_label": "kinky",
                "mask_coverage": 0.21847765437347222
            }
        },
        {
            "id": 111,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/011.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Волнистые",
                        "correct": true
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Волнистые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 215,
                "original_class_id": 1,
                "original_label": "wavy",
                "mask_coverage": 0.2813060675606602
            }
        },
        {
            "id": 112,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/012.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": true
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Косы",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Короткая мужская стрижка».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 913,
                "original_class_id": 6,
                "original_label": "short-men",
                "mask_coverage": 0.5702316561368422
            }
        },
        {
            "id": 113,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/013.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": true
                    },
                    {
                        "text": "Дреды",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Волнистые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 295,
                "original_class_id": 1,
                "original_label": "wavy",
                "mask_coverage": 0.311391
            }
        },
        {
            "id": 114,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/014.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": true
                    },
                    {
                        "text": "Косы",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 392,
                "original_class_id": 2,
                "original_label": "curly",
                "mask_coverage": 0.2731483784415252
            }
        },
        {
            "id": 115,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/015.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": true
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Прямые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 119,
                "original_class_id": 0,
                "original_label": "straight",
                "mask_coverage": 0.2937122610171994
            }
        },
        {
            "id": 116,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/016.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": true
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 318,
                "original_class_id": 2,
                "original_label": "curly",
                "mask_coverage": 0.6014313129697745
            }
        },
        {
            "id": 117,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/017.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": true
                    },
                    {
                        "text": "Косы",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Короткая мужская стрижка».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 1004,
                "original_class_id": 6,
                "original_label": "short-men",
                "mask_coverage": 0.16798771121351766
            }
        },
        {
            "id": 118,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/018.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": true
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Короткая мужская стрижка».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 979,
                "original_class_id": 6,
                "original_label": "short-men",
                "mask_coverage": 0.3777131907194096
            }
        },
        {
            "id": 119,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/019.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Косы",
                        "correct": true
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Косы».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 630,
                "original_class_id": 4,
                "original_label": "braids",
                "mask_coverage": 0.4160907045665953
            }
        },
        {
            "id": 120,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/020.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": true
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Волнистые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 233,
                "original_class_id": 1,
                "original_label": "wavy",
                "mask_coverage": 0.4108061292471685
            }
        },
        {
            "id": 121,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/021.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": true
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 320,
                "original_class_id": 2,
                "original_label": "curly",
                "mask_coverage": 0.3111750776031843
            }
        },
        {
            "id": 122,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/022.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Короткая мужская стрижка».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 973,
                "original_class_id": 6,
                "original_label": "short-men",
                "mask_coverage": 0.20457502798738023
            }
        },
        {
            "id": 123,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/023.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Косы",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Очень кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 550,
                "original_class_id": 3,
                "original_label": "kinky",
                "mask_coverage": 0.22588819875776397
            }
        },
        {
            "id": 124,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/024.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Косы",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Дреды",
                        "correct": true
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Дреды».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 852,
                "original_class_id": 5,
                "original_label": "dreadlocks",
                "mask_coverage": 0.29894082525661475
            }
        },
        {
            "id": 125,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/025.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": true
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Косы",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Короткая мужская стрижка».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 1032,
                "original_class_id": 6,
                "original_label": "short-men",
                "mask_coverage": 0.135005
            }
        },
        {
            "id": 126,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/026.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Дреды",
                        "correct": true
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Дреды».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 805,
                "original_class_id": 5,
                "original_label": "dreadlocks",
                "mask_coverage": 0.5181595292579274
            }
        },
        {
            "id": 127,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/027.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Волнистые",
                        "correct": true
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Волнистые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 218,
                "original_class_id": 1,
                "original_label": "wavy",
                "mask_coverage": 0.4257946363613557
            }
        },
        {
            "id": 128,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/028.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Волнистые",
                        "correct": true
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Косы",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Волнистые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 163,
                "original_class_id": 1,
                "original_label": "wavy",
                "mask_coverage": 0.27556076509137406
            }
        },
        {
            "id": 129,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/029.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": true
                    },
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Прямые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 121,
                "original_class_id": 0,
                "original_label": "straight",
                "mask_coverage": 0.2046698113207547
            }
        },
        {
            "id": 130,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/030.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Дреды",
                        "correct": true
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Дреды».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 886,
                "original_class_id": 5,
                "original_label": "dreadlocks",
                "mask_coverage": 0.272625
            }
        },
        {
            "id": 131,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/031.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": true
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Очень кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 522,
                "original_class_id": 3,
                "original_label": "kinky",
                "mask_coverage": 0.17154997931976984
            }
        },
        {
            "id": 132,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/032.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Косы",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Косы».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 623,
                "original_class_id": 4,
                "original_label": "braids",
                "mask_coverage": 0.5618200219279751
            }
        },
        {
            "id": 133,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/033.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Косы",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Короткая мужская стрижка».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 976,
                "original_class_id": 6,
                "original_label": "short-men",
                "mask_coverage": 0.23727667958064055
            }
        },
        {
            "id": 134,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/034.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Косы",
                        "correct": true
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Косы».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 747,
                "original_class_id": 4,
                "original_label": "braids",
                "mask_coverage": 0.17601613911800612
            }
        },
        {
            "id": 135,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/035.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Дреды",
                        "correct": true
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Косы",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Дреды».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 813,
                "original_class_id": 5,
                "original_label": "dreadlocks",
                "mask_coverage": 0.39811663368641603
            }
        },
        {
            "id": 136,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/036.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Косы",
                        "correct": true
                    },
                    {
                        "text": "Дреды",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Косы».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 712,
                "original_class_id": 4,
                "original_label": "braids",
                "mask_coverage": 0.5634855860320052
            }
        },
        {
            "id": 137,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/037.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Очень кудрявые",
                        "correct": true
                    },
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Косы",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Очень кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 484,
                "original_class_id": 3,
                "original_label": "kinky",
                "mask_coverage": 0.3059137931034483
            }
        },
        {
            "id": 138,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/038.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": true
                    },
                    {
                        "text": "Дреды",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 449,
                "original_class_id": 2,
                "original_label": "curly",
                "mask_coverage": 0.38679640718562874
            }
        },
        {
            "id": 139,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/039.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Прямые",
                        "correct": true
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Прямые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 37,
                "original_class_id": 0,
                "original_label": "straight",
                "mask_coverage": 0.211808
            }
        },
        {
            "id": 140,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/040.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": true
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Волнистые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 239,
                "original_class_id": 1,
                "original_label": "wavy",
                "mask_coverage": 0.593046018991965
            }
        },
        {
            "id": 141,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/041.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Косы",
                        "correct": true
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Косы».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 704,
                "original_class_id": 4,
                "original_label": "braids",
                "mask_coverage": 0.5977306817631973
            }
        },
        {
            "id": 142,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/042.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Прямые",
                        "correct": true
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Прямые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 11,
                "original_class_id": 0,
                "original_label": "straight",
                "mask_coverage": 0.32046585648148146
            }
        },
        {
            "id": 143,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/043.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Дреды",
                        "correct": true
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Дреды».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 789,
                "original_class_id": 5,
                "original_label": "dreadlocks",
                "mask_coverage": 0.5351081602056115
            }
        },
        {
            "id": 144,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/044.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": true
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Дреды",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Короткая мужская стрижка».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 1000,
                "original_class_id": 6,
                "original_label": "short-men",
                "mask_coverage": 0.2521118856332703
            }
        },
        {
            "id": 145,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/045.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Дреды",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Дреды».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 898,
                "original_class_id": 5,
                "original_label": "dreadlocks",
                "mask_coverage": 0.4405017006802721
            }
        },
        {
            "id": 146,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/046.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Косы",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Волнистые",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 398,
                "original_class_id": 2,
                "original_label": "curly",
                "mask_coverage": 0.30962444451869425
            }
        },
        {
            "id": 147,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/047.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Очень кудрявые",
                        "correct": true
                    },
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Очень кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 569,
                "original_class_id": 3,
                "original_label": "kinky",
                "mask_coverage": 0.35714312272495735
            }
        },
        {
            "id": 148,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/048.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Короткая мужская стрижка",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 407,
                "original_class_id": 2,
                "original_label": "curly",
                "mask_coverage": 0.2904838827997862
            }
        },
        {
            "id": 149,
            "type": "media-quiz",
            "data": {
                "eyebrow": "РАСПОЗНАВАНИЕ",
                "title": "Определи тип волос",
                "lead": "Посмотри на изображение и выбери наиболее подходящее описание.",
                "image": "/content/images/figaro/049.jpg",
                "imageAlt": "Фотография волос",
                "question": "Какой класс волос представлен на фотографии?",
                "options": [
                    {
                        "text": "Дреды",
                        "correct": false
                    },
                    {
                        "text": "Кудрявые",
                        "correct": false
                    },
                    {
                        "text": "Прямые",
                        "correct": false
                    },
                    {
                        "text": "Очень кудрявые",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Это категория «Очень кудрявые».",
                    "retry": "Посмотри ещё раз. Сравни форму и структуру волос с предложенными вариантами."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "frame": 560,
                "original_class_id": 3,
                "original_label": "kinky",
                "mask_coverage": 0.409093056414485
            }
        },
        {
            "id": 249,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/050.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/051.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.12492226148409893,
                "value_b": 0.4385822051256432,
                "frame_a": 245,
                "frame_b": 980
            }
        },
        {
            "id": 250,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/037.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/052.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.3059137931034483,
                "value_b": 0.4219315672383079,
                "frame_a": 484,
                "frame_b": 554
            }
        },
        {
            "id": 251,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/053.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/054.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.22995995669858219,
                "value_b": 0.3321285556686516,
                "frame_a": 92,
                "frame_b": 31
            }
        },
        {
            "id": 252,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/055.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/056.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.43110725551213586,
                "value_b": 0.5836407715821651,
                "frame_a": 658,
                "frame_b": 370
            }
        },
        {
            "id": 253,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/057.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/058.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.45856049363430446,
                "value_b": 0.25815914259447426,
                "frame_a": 766,
                "frame_b": 126
            }
        },
        {
            "id": 254,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/059.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/060.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.21569777992861897,
                "value_b": 0.3996148352208958,
                "frame_a": 905,
                "frame_b": 190
            }
        },
        {
            "id": 255,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/061.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/062.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.32083838177212004,
                "value_b": 0.1928764534883721,
                "frame_a": 3,
                "frame_b": 1001
            }
        },
        {
            "id": 256,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/063.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/064.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.26248993810357046,
                "value_b": 0.3170928716314112,
                "frame_a": 169,
                "frame_b": 244
            }
        },
        {
            "id": 257,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/065.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/066.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.23187962962962963,
                "value_b": 0.3036218963727812,
                "frame_a": 841,
                "frame_b": 364
            }
        },
        {
            "id": 258,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/067.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/068.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.44468789407313997,
                "value_b": 0.18408214717753332,
                "frame_a": 732,
                "frame_b": 937
            }
        },
        {
            "id": 259,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/018.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/066.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.3777131907194096,
                "value_b": 0.3036218963727812,
                "frame_a": 979,
                "frame_b": 364
            }
        },
        {
            "id": 260,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/069.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/070.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.24105062296554047,
                "value_b": 0.4045701080379664,
                "frame_a": 656,
                "frame_b": 167
            }
        },
        {
            "id": 261,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/071.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/072.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.20609239227806145,
                "value_b": 0.4502793769946033,
                "frame_a": 824,
                "frame_b": 23
            }
        },
        {
            "id": 262,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/073.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/008.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.21766789215686275,
                "value_b": 0.43324295010845987,
                "frame_a": 530,
                "frame_b": 810
            }
        },
        {
            "id": 263,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/074.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/055.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.37921831955922863,
                "value_b": 0.43110725551213586,
                "frame_a": 176,
                "frame_b": 658
            }
        },
        {
            "id": 264,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/075.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/076.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.19678708228767666,
                "value_b": 0.5120561908432909,
                "frame_a": 535,
                "frame_b": 348
            }
        },
        {
            "id": 265,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/077.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/078.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.21504760541198367,
                "value_b": 0.4828848968729208,
                "frame_a": 778,
                "frame_b": 200
            }
        },
        {
            "id": 266,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/056.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/079.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.5836407715821651,
                "value_b": 0.1933467336683417,
                "frame_a": 370,
                "frame_b": 405
            }
        },
        {
            "id": 267,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/017.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/080.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.16798771121351766,
                "value_b": 0.3331196821314066,
                "frame_a": 1004,
                "frame_b": 557
            }
        },
        {
            "id": 268,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/081.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/006.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.5364095728191456,
                "value_b": 0.41301395233979504,
                "frame_a": 664,
                "frame_b": 106
            }
        },
        {
            "id": 269,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/082.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/083.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.40103766409319663,
                "value_b": 0.4507079046904205,
                "frame_a": 804,
                "frame_b": 171
            }
        },
        {
            "id": 270,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/084.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/085.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.41302431535680684,
                "value_b": 0.4756857152658326,
                "frame_a": 2,
                "frame_b": 250
            }
        },
        {
            "id": 271,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/086.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/087.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.17751588921716863,
                "value_b": 0.5211022480058013,
                "frame_a": 53,
                "frame_b": 323
            }
        },
        {
            "id": 272,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/088.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/089.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.2609147540983607,
                "value_b": 0.14954233870967742,
                "frame_a": 825,
                "frame_b": 445
            }
        },
        {
            "id": 273,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО МАСКЕ",
                "title": "Где волос занимает большую площадь?",
                "lead": "Посмотри на оба изображения и выбери образец, где область волос занимает большую долю изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/090.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/091.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь сравнивается не название причёски, а площадь области волос.",
                    "retry": "Попробуй ещё раз. Сравни, какую часть кадра занимает область волос."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_coverage",
                "value_a": 0.5225802531456242,
                "value_b": 0.4387070337553745,
                "frame_a": 175,
                "frame_b": 327
            }
        },
        {
            "id": 374,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/092.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/093.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.434,
                "value_b": 0.7284991568296796,
                "frame_a": 1040,
                "frame_b": 675
            }
        },
        {
            "id": 375,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/079.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/094.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.575,
                "value_b": 0.9650205761316872,
                "frame_a": 405,
                "frame_b": 848
            }
        },
        {
            "id": 376,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/095.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/096.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.5587431693989071,
                "value_b": 0.8848580441640379,
                "frame_a": 359,
                "frame_b": 637
            }
        },
        {
            "id": 377,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/097.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/079.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.8853974121996303,
                "value_b": 0.575,
                "frame_a": 143,
                "frame_b": 405
            }
        },
        {
            "id": 378,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/098.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/099.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.8147410358565738,
                "value_b": 0.9383116883116883,
                "frame_a": 372,
                "frame_b": 816
            }
        },
        {
            "id": 379,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/100.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/101.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.7523629489603024,
                "value_b": 1.0,
                "frame_a": 932,
                "frame_b": 760
            }
        },
        {
            "id": 380,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/102.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/103.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.899,
                "value_b": 0.8180212014134276,
                "frame_a": 621,
                "frame_b": 1008
            }
        },
        {
            "id": 381,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/104.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/105.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.6163410301953819,
                "value_b": 0.7420634920634921,
                "frame_a": 696,
                "frame_b": 839
            }
        },
        {
            "id": 382,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/106.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/107.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.992818671454219,
                "value_b": 0.560145808019441,
                "frame_a": 189,
                "frame_b": 561
            }
        },
        {
            "id": 383,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/108.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/109.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.8775193798449612,
                "value_b": 0.6928838951310862,
                "frame_a": 865,
                "frame_b": 951
            }
        },
        {
            "id": 384,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/110.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/111.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.6734955185659411,
                "value_b": 0.345,
                "frame_a": 394,
                "frame_b": 591
            }
        },
        {
            "id": 385,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/112.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/113.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.684,
                "value_b": 0.5745614035087719,
                "frame_a": 566,
                "frame_b": 613
            }
        },
        {
            "id": 386,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/114.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/055.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.769,
                "value_b": 1.0,
                "frame_a": 743,
                "frame_b": 658
            }
        },
        {
            "id": 387,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/115.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/116.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.9729187562688064,
                "value_b": 0.7821782178217822,
                "frame_a": 791,
                "frame_b": 1044
            }
        },
        {
            "id": 388,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/117.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/118.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.496,
                "value_b": 1.0,
                "frame_a": 276,
                "frame_b": 837
            }
        },
        {
            "id": 389,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/119.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/120.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.8686131386861314,
                "value_b": 0.5095923261390888,
                "frame_a": 719,
                "frame_b": 269
            }
        },
        {
            "id": 390,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/121.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/003.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.8908765652951699,
                "value_b": 0.976,
                "frame_a": 38,
                "frame_b": 145
            }
        },
        {
            "id": 391,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/122.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/123.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.5172413793103449,
                "value_b": 0.8888888888888888,
                "frame_a": 527,
                "frame_b": 7
            }
        },
        {
            "id": 392,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/124.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/125.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.7183098591549296,
                "value_b": 1.0,
                "frame_a": 465,
                "frame_b": 840
            }
        },
        {
            "id": 393,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/126.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/127.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.8188976377952756,
                "value_b": 0.6200941915227629,
                "frame_a": 100,
                "frame_b": 460
            }
        },
        {
            "id": 394,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/128.jpg",
                        "alt": "Образец A",
                        "correct": true
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/129.jpg",
                        "alt": "Образец B",
                        "correct": false
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.699,
                "value_b": 0.6103448275862069,
                "frame_a": 447,
                "frame_b": 537
            }
        },
        {
            "id": 395,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/130.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/131.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.38259958071278827,
                "value_b": 0.9908466819221968,
                "frame_a": 228,
                "frame_b": 336
            }
        },
        {
            "id": 396,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/132.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/093.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.496,
                "value_b": 0.7284991568296796,
                "frame_a": 1028,
                "frame_b": 675
            }
        },
        {
            "id": 397,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/133.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/074.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.698,
                "value_b": 0.8136363636363636,
                "frame_a": 8,
                "frame_b": 176
            }
        },
        {
            "id": 398,
            "type": "pair-quiz",
            "data": {
                "eyebrow": "СРАВНЕНИЕ ПО ФОРМЕ",
                "title": "Где область волос выше?",
                "lead": "Сравни два изображения и выбери образец, где область волос занимает большую долю высоты изображения.",
                "options": [
                    {
                        "label": "Образец A",
                        "image": "/content/images/figaro/134.jpg",
                        "alt": "Образец A",
                        "correct": false
                    },
                    {
                        "label": "Образец B",
                        "image": "/content/images/figaro/081.jpg",
                        "alt": "Образец B",
                        "correct": true
                    }
                ],
                "feedback": {
                    "correct": "Верно. Здесь используется геометрический признак области волос.",
                    "retry": "Попробуй ещё раз. Сравни вертикальный размер области волос на двух изображениях."
                }
            },
            "source": {
                "dataset": "figaro1k",
                "feature": "mask_height_ratio",
                "value_a": 0.48891481913652274,
                "value_b": 0.9133858267716536,
                "frame_a": 570,
                "frame_b": 664
            }
        }
    ]
};
