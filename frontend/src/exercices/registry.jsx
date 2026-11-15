import HotspotQuiz from "./photo/HotspotQuiz";
import ColorPaletteQuiz from "./photo/ColorPaletteQuiz";
import CapsuleBuilderQuiz from "./photo/CapsuleBuilderQuiz";
import LayeringBuilderQuiz from "./photo/LayeringBuilderQuiz";
import MoodboardQuiz from "./photo/MoodboardQuiz";
import SwipeReviewQuiz from "./photo/SwipeReviewQuiz";
import TextureZoomQuiz from "./photo/TextureZoomQuiz";
import TimelineQuiz from "./photo/TimelineQuiz";
import TrendCompareQuiz from "./photo/TrendCompareQuiz";
import VisualMatch from "./photo/VisualMatch";
import PhotoSingleChoice from "./photo/PhotoSingleChoice";
import PhotoFillBlank from "./photo/PhotoFillBlank";
import PhotoTrueFalse from "./photo/PhotoTrueFalse";
import PhotoMatch from "./photo/PhotoMatch";
import PhotoDescribe from "./photo/DescribeOutfitQuiz";
import PhotoFlashcards from "./photo/FlashcardsQuiz";
import VisualFlashTrainer from "./photo/VisualFlashTrainer";



import BugHunter from "./text/BugHunter";
import Categorization from "./text/Categorization";
import FillintheBlank from "./text/FillintheBlank";
import MultiSelect from "./text/MultiSelect";
import SingleChoice from "./text/SingleChoice";
import StepOrdering from "./text/StepOrdering";
import TestQuiz from "./text/TestQuiz";


import CinematicCaptionQuiz from './photo/CinematicCaptionQuiz';

// ── SISFLOW пилотный модуль «Color Lock» (обёртка над ColorPaletteQuiz) ────
import ColorLockModule from "./flow/ColorLockModule";



export const CATEGORIES = [
  { id: "all", label: "Все", count: 18 },
  { id: "photo", label: "По фото", count: 10 },
  { id: "text", label: "Текстовые", count: 7 },
  { id: "flow", label: "SisFlow", count: 1 },
];

export const EXERCISES = [
  // ── photo ─────────────────────────────────────
  {
    slug: "visual-flash",
    format: "visual_flash",
    category: "photo",
    title: "VisualFlashTrainer",
    titleRu: "Визуальный Flash-тренажёр",
    tag: "SisFlow",
    level: 2,
    description: "Короткие визуальные предъявления, распознавание символа, адаптивная скорость и статистика.",
    component: VisualFlashTrainer,
    standalone: true,
    sample: {
      id: "visual-flash-demo",
      title: "Тренажёр визуального внимания",
      instruction: "Запомни целевой символ. Затем распознай его среди коротких визуальных предъявлений.",
      flash_ms: 150,
      rounds: 8
    }
  },
  {
    slug: "hotspot",
    format: "hotspot",
    category: "photo",
    title: "HotspotQuiz",
    titleRu: "Hotspot — точка на фото",
    tag: "Фото",
    description: "Кликните на нужный элемент одежды на фотографии.",
    component: HotspotQuiz,
  },
  {
    slug: "color-palette-quiz",
    format: "color_palette_quiz",
    category: "photo",
    title: "ColorPaletteQuiz",
    titleRu: "Цветовая палитра",
    tag: "Фото",
    description: "Соберите палитру, соответствующую заданному образу.",
    component: ColorPaletteQuiz,
  },
  {
    slug: "capsule-builder",
    format: "capsule_builder",
    category: "photo",
    title: "CapsuleBuilderQuiz",
    titleRu: "Сборка капсулы",
    tag: "Фото",
    description: "Соберите капсульный гардероб из предложенных вещей.",
    component: CapsuleBuilderQuiz,
  },
  {
    slug: "layering-builder",
    format: "layering_builder",
    category: "photo",
    title: "LayeringBuilderQuiz",
    titleRu: "Многослойность",
    tag: "Фото",
    description: "Постройте правильный многослойный образ.",
    component: LayeringBuilderQuiz,
  },
  {
    slug: "moodboard",
    format: "moodboard",
    category: "photo",
    title: "MoodboardQuiz",
    titleRu: "Мудборд",
    tag: "Фото",
    description: "Подберите изображения под заданное настроение.",
    component: MoodboardQuiz,
  },
  {
    slug: "swipe-review",
    format: "swipe_review",
    category: "photo",
    title: "SwipeReviewQuiz",
    titleRu: "Свайп-обзор",
    tag: "Фото",
    description: "Оцените образы свайпом: нравится / не нравится.",
    component: SwipeReviewQuiz,
  },
  {
    slug: "texture-zoom",
    format: "texture_zoom",
    category: "photo",
    title: "TextureZoomQuiz",
    titleRu: "Фактура ткани",
    tag: "Фото",
    description: "Определите ткань по увеличенному фрагменту.",
    component: TextureZoomQuiz,
  },
  {
    slug: "timeline",
    format: "timeline",
    category: "photo",
    title: "TimelineQuiz",
    titleRu: "Таймлайн моды",
    tag: "Фото",
    description: "Расставьте образы в хронологическом порядке.",
    component: TimelineQuiz,
  },
  {
    slug: "trend-compare",
    format: "trend_compare",
    category: "photo",
    title: "TrendCompareQuiz",
    titleRu: "Сравнение трендов",
    tag: "Фото",
    description: "Сравните два образа и выберите актуальный.",
    component: TrendCompareQuiz,
  },
  {
    slug: "visual-match",
    format: "visual_match",
    category: "photo",
    title: "VisualMatch",
    titleRu: "Визуальное соответствие",
    tag: "Фото",
    description: "Соедините пары: деталь одежды и её название.",
    component: VisualMatch,
  },
  // ── text ──────────────────────────────────────
  {
    slug: "bug-hunter",
    format: "bug_hunter",
    category: "text",
    title: "BugHunter",
    titleRu: "Охота за ошибками",
    tag: "Текст",
    description: "Найдите ошибки в описании образа.",
    component: BugHunter,
  },
  {
    slug: "categorization",
    format: "categorization",
    category: "text",
    title: "Categorization",
    titleRu: "Категоризация",
    tag: "Текст",
    description: "Разложите элементы по смысловым категориям.",
    component: Categorization,
  },
  {
    slug: "fill-blank",
    format: "fill_blank",
    category: "text",
    title: "FillintheBlank",
    titleRu: "Заполните пропуск",
    tag: "Текст",
    description: "Вставьте пропущенное слово в определение.",
    component: FillintheBlank,
  },
  {
    slug: "multi-select",
    format: "multi_select",
    category: "text",
    title: "MultiSelect",
    titleRu: "Множественный выбор",
    tag: "Текст",
    description: "Выберите все правильные варианты из списка.",
    component: MultiSelect,
  },
  {
    slug: "single-choice",
    format: "single_choice",
    category: "text",
    title: "SingleChoice",
    titleRu: "Одиночный выбор",
    tag: "Текст",
    description: "Выберите один правильный ответ.",
    component: SingleChoice,
  },
  {
    slug: "step-ordering",
    format: "step_ordering",
    category: "text",
    title: "StepOrdering",
    titleRu: "Порядок шагов",
    tag: "Текст",
    description: "Расположите шаги процесса в правильном порядке.",
    component: StepOrdering,
  },
  {
    slug: "test-quiz",
    format: "test_quiz",
    category: "text",
    title: "TestQuiz",
    titleRu: "Тест",
    tag: "Текст",
    description: "Пройдите короткий тест по теории стиля.",
    component: TestQuiz,
  },
  // --- НОВЫЕ ФОТО-ФОРМАТЫ ---
  // --- НОВЫЕ ФОТО-ФОРМАТЫ (с демо-данными для страницы Практики) ---
  {
    slug: "photo-single-choice",
    format: "photo_single_choice", // <--- добавить
    category: "photo",
    title: "PhotoSingleChoice",
    titleRu: "Выбор по фото",
    tag: "Фото",
    description: "Выберите правильный ответ, глядя на фотографию.",
    component: PhotoSingleChoice,
    sample: {
      prompt: "Что это за вещь на фото?",
      options: ["Свитшот", "Худи", "Кардиган"],
      answer: 0,
      explanation: "Это свитшот, так как у него круглая горловина и нет капюшона.",
      photo: { slot: "p-l1-sweatshirt" }
    }
  },
  {
    slug: "photo-fill-blank",
    format: "photo_fill_blank", // <--- добавить
    category: "text",
    title: "PhotoFillBlank",
    titleRu: "Заполни пропуск по фото",
    tag: "Текст",
    description: "Впишите правильный термин, глядя на изображение.",
    component: PhotoFillBlank,
    sample: {
      prompt: "Джинсы облегают ногу по всей длине. Это ___.",
      answers: ["скинни", "skinny"],
      explanation: "Скинни — это облегающий фасон джинсов.",
      photo: { slot: "auto-006jpg" } // слот из базы
    }
  },
  {
    slug: "photo-true-false",
    format: "photo_true_false", // <--- добавить
    category: "photo",
    title: "PhotoTrueFalse",
    titleRu: "Верно / Неверно",
    tag: "Фото",
    description: "Оцените, соответствует ли утверждение изображению.",
    component: PhotoTrueFalse,
    sample: {
      prompt: "Этот топ имеет вырез-лодочку?",
      answer: true,
      explanation: "Да, это широкий горизонтальный вырез.",
      photo: { slot: "p-l1-boat" }
    }
  },
  {
    slug: "photo-match",
    format: "photo_match", // <--- добавить
    category: "photo",
    title: "PhotoMatch",
    titleRu: "Сопоставление фото",
    tag: "Фото",
    description: "Соедините фотографии с их названиями.",
    component: PhotoMatch,
    sample: {
      prompt: "Соедините фото и фасон джинсов.",
      pairs: [
        { photo: { slot: "p-l1-mom" }, label: "Mom-джинсы" },
        { photo: { slot: "p-l1-bootcut" }, label: "Буткат" }
      ],
      explanation: "Mom-джинсы свободны от бедра, а буткат расширяется от колена."
    }
  },
  {
    slug: "photo-describe",
    format: "photo_describe", // <--- добавить
    category: "photo",
    title: "PhotoDescribe",
    titleRu: "Опиши образ",
    tag: "Фото",
    description: "Опишите образ своими словами.",
    component: PhotoDescribe,
    sample: {
      prompt: "Опишите образ: вещь, фактура, обувь.",
      keywords: [{ re: "ажур", label: "ажур", weight: 1 }],
      explanation: "Белый вязаный топ ажурной вязки...",
      photo: { slot: "p-l1-crochet" }
    }
  },
  {
    slug: "photo-flashcards",
    format: "photo_flashcards", // <--- добавить
    category: "photo",
    title: "PhotoFlashcards",
    titleRu: "Флешкарты",
    tag: "Фото",
    description: "Режим изучения: фото спереди, разбор на обороте.",
    component: PhotoFlashcards,
    sample: {
      cards: [
        {
          photo: { slot: "p-l1-overalls" },
          title: "Джинсовый комбинезон",
          composition: "Голубой wide-leg, лямки.",
          where: "Прогулки, фестивали",
          tip: "Комбинезон диктует пропорции, остальное должно быть минимальным."
        }
      ]
    }
  },

  {
    slug: "cinematic-caption",
    format: "cinematic_caption",
    category: "photo",
    title: "CinematicCaptionQuiz",
    titleRu: "Кинематографический капшен (SisFlow)",
    tag: "SisFlow",
    description: "Раздельное впитывание образа и текста с глубинным тестом на ловушки Евгения.",
    component: CinematicCaptionQuiz,
    sample: {
      caption: {
        text: "Шёлк не прощает суеты. Он скользит только по расслабленным плечам.",
        timing: { image_first_ms: 2500, text_fade_ms: 1200 }
      },
      quiz: {
        prompt: "Евгения, вчитайся. О чем на самом деле этот капшен?",
        options: [
          {
            text: "Нужно купить дорогое шелковое платье, чтобы выглядеть хорошо",
            trap_type: "envy_appearance",
            trap_feedback: "Евгений услышал призыв к потреблению и зависти. Выдохни. Ингрид не про покупки."
          },
          {
            text: "Ткань диктует твое физическое состояние: чтобы она смотрелась, ты должна замедлиться и расслабить тело",
            correct: true,
            feedback: "Верно, умница. Ты увидела связь между фактурой и твоей соматикой. Расслабь плечи."
          },
          {
            text: "Шёлк — это сложная ткань, требующая особого ухода и химчистки",
            trap_type: "male_logic",
            trap_feedback: "Евгений включил бытовую логику и уход за вещами. Останови его. Мы говорим об ощущениях."
          }
        ],
        answer: 1
      },
      photo: { slot: "p-silk-mirror" } // Убедись, что этот слот есть в твоем photoSlotContext, или замени на любой существующий (например, 'p-l1-dress')
    }
  },
  {
    // ── Пилотный модуль «Color Lock» (обёртка над ColorPaletteQuiz) ────────
    // 5 уровней × 8 раундов = 40 раундов. Прогрессия и контент — внутри
    // flow/colorLockContent.js и flow/colorLockProgression.js.
    // standalone: true — Practice.jsx запустит его напрямую через sample.
    slug: "color-lock-module",
    format: "color_lock_module",
    category: "flow",
    title: "ColorLockModule",
    titleRu: "Color Lock — цветовой импринтинг",
    tag: "SisFlow",
    level: 2,
    description: "5 уровней, 40 раундов. Прогрессия, розовая валюта, useMetrics + QuizResult.",
    component: ColorLockModule,
    standalone: true,
    sample: {
      id: "color-lock-module",
      title: "Color Lock",
      instruction: "Цветовой импринтинг. Узнавай розовый, собирай палитры, формировай цветовое тело.",
      // persistKey по умолчанию: "sisflow_color_lock_pilot"
      // progression переопределяется через sample.progression (см. colorLockProgression.js)
    }
  }




];