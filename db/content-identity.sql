BEGIN;

-- identity.osnova-sissifikacii.definition
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.osnova-sissifikacii.definition$kb$, t.id, $kb$concept$kb$, $kb$Сиссификация — не переодевание$kb$, $kb$Глубинная трансформация, а не смена гардероба и не ролевая игра.$kb$, $kb$Сиссификация — не смена гардероба и не ролевая игра, а междисциплинарная трансформация: психология, физиология, эстетика и социальное поведение.

Речь о добровольном отказе от привилегий и паттернов традиционной маскулинности в пользу подчинения, эстетики и роли второго плана. Одежда и косметика здесь — инструменты изменения самоощущения, а не цель.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 5, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$1$kb$
FROM public.kb_topics t WHERE t.code = $kb$osnova-sissifikacii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.osnova-sissifikacii.definition$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, $kb$Сгруппировано по темам$kb$, NULL,
       $kb$1. Суть процесса сиссификации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.osnova-sissifikacii.definition$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$bazovoe$kb$, $kb$bazovoe$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.osnova-sissifikacii.definition$kb$ AND tg.code = $kb$bazovoe$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$terminologiya$kb$, $kb$terminologiya$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.osnova-sissifikacii.definition$kb$ AND tg.code = $kb$terminologiya$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.osnova-sissifikacii.definition$kb$ AND b.code = $kb$identity.osnova-sissifikacii.scope$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.osnova-sissifikacii.definition$kb$ AND b.code = $kb$identity.otlichiya-muzhchina-sissi.vektor-voli$kb$
ON CONFLICT DO NOTHING;

-- identity.osnova-sissifikacii.scope
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.osnova-sissifikacii.scope$kb$, t.id, $kb$concept$kb$, $kb$Четыре области трансформации$kb$, $kb$Психология, физиология, эстетика и социальное поведение меняются вместе.$kb$, $kb$Процесс затрагивает четыре области одновременно: психологию, физиологию, эстетику и социальное поведение. Работа только с внешностью даёт маскарад, работа только с психикой — невыраженное состояние.

Поэтому в документе внешние атрибуты описаны как инструменты, а не как самостоятельная цель.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$1$kb$
FROM public.kb_topics t WHERE t.code = $kb$osnova-sissifikacii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.osnova-sissifikacii.scope$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$1. Суть процесса сиссификации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.osnova-sissifikacii.scope$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$bazovoe$kb$, $kb$bazovoe$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.osnova-sissifikacii.scope$kb$ AND tg.code = $kb$bazovoe$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.osnova-sissifikacii.scope$kb$ AND b.code = $kb$identity.osnova-sissifikacii.definition$kb$
ON CONFLICT DO NOTHING;

-- identity.osnova-sissifikacii.tri-komponenta
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.osnova-sissifikacii.tri-komponenta$kb$, t.id, $kb$concept$kb$, $kb$Три компонента фундамента$kb$, $kb$Готовность, системная рутина и внешнее руководство.$kb$, $kb$Фундамент держится на трёх компонентах: психологическая готовность к деконструкции «Я», системный подход с ежедневной рутиной и внешнее руководство наставника или партнёра.

Без любого из трёх процесс либо не начинается, либо распадается: одна мотивация без системы выгорает, система без руководства теряет направление.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 5, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$1$kb$
FROM public.kb_topics t WHERE t.code = $kb$osnova-sissifikacii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.osnova-sissifikacii.tri-komponenta$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$1. Суть процесса сиссификации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.osnova-sissifikacii.tri-komponenta$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$bazovoe$kb$, $kb$bazovoe$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.osnova-sissifikacii.tri-komponenta$kb$ AND tg.code = $kb$bazovoe$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.osnova-sissifikacii.tri-komponenta$kb$ AND b.code = $kb$identity.osnova-sissifikacii.readiness$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.osnova-sissifikacii.tri-komponenta$kb$ AND b.code = $kb$identity.osnova-sissifikacii.routine$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.osnova-sissifikacii.tri-komponenta$kb$ AND b.code = $kb$identity.osnova-sissifikacii.guidance$kb$
ON CONFLICT DO NOTHING;

-- identity.osnova-sissifikacii.readiness
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.osnova-sissifikacii.readiness$kb$, t.id, $kb$concept$kb$, $kb$Психологическая готовность к деконструкции «Я»$kb$, $kb$Искреннее желание и готовность отказаться от привилегий доминантного пола.$kb$, $kb$Первый компонент — искреннее желание избавиться от груза маскулинности и готовность отказаться от привилегий доминантного пола.

Это не любопытство и не игра: без добровольного согласия дальнейшие шаги превращаются в насилие над собой и быстро заканчиваются откатом.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$1$kb$
FROM public.kb_topics t WHERE t.code = $kb$osnova-sissifikacii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.osnova-sissifikacii.readiness$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$1. Суть процесса сиссификации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.osnova-sissifikacii.readiness$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$bazovoe$kb$, $kb$bazovoe$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.osnova-sissifikacii.readiness$kb$ AND tg.code = $kb$bazovoe$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$psihologiya$kb$, $kb$psihologiya$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.osnova-sissifikacii.readiness$kb$ AND tg.code = $kb$psihologiya$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.osnova-sissifikacii.readiness$kb$ AND b.code = $kb$identity.osnova-sissifikacii.tri-komponenta$kb$
ON CONFLICT DO NOTHING;

-- identity.osnova-sissifikacii.routine
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.osnova-sissifikacii.routine$kb$, t.id, $kb$method$kb$, $kb$Системность важнее интенсивности$kb$, $kb$Ежедневные ритуалы ухода, депиляция, походка и манеры.$kb$, $kb$Второй компонент — рутина: ежедневные ритуалы ухода за кожей, депиляция, упражнения на походку и манеры.

Ключевое слово — ежедневные. Редкие интенсивные усилия дают всплеск и откат, а короткая повторяемая практика закрепляет навык и образ. Без системы образ распадается.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$1$kb$
FROM public.kb_topics t WHERE t.code = $kb$osnova-sissifikacii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.osnova-sissifikacii.routine$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$1. Суть процесса сиссификации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.osnova-sissifikacii.routine$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$metod$kb$, $kb$metod$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.osnova-sissifikacii.routine$kb$ AND tg.code = $kb$metod$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$rutina$kb$, $kb$rutina$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.osnova-sissifikacii.routine$kb$ AND tg.code = $kb$rutina$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.osnova-sissifikacii.routine$kb$ AND b.code = $kb$identity.osnova-sissifikacii.tri-komponenta$kb$
ON CONFLICT DO NOTHING;

-- identity.osnova-sissifikacii.guidance
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.osnova-sissifikacii.guidance$kb$, t.id, $kb$method$kb$, $kb$Внешнее руководство и безопасная среда$kb$, $kb$Наставник направляет процесс, а среда исключает осуждение.$kb$, $kb$Третий компонент — наставник или партнёр (Keyholder, Dominant), который направляет процесс, поощряет успехи и пресекает маскулинные проявления.

Второе условие — безопасное пространство, исключающее социальное осуждение. Без него любая практика превращается в риск разоблачения и включает защитные реакции вместо изменения.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$1$kb$
FROM public.kb_topics t WHERE t.code = $kb$osnova-sissifikacii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.osnova-sissifikacii.guidance$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$1. Суть процесса сиссификации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.osnova-sissifikacii.guidance$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$metod$kb$, $kb$metod$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.osnova-sissifikacii.guidance$kb$ AND tg.code = $kb$metod$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$sreda$kb$, $kb$sreda$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.osnova-sissifikacii.guidance$kb$ AND tg.code = $kb$sreda$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.osnova-sissifikacii.guidance$kb$ AND b.code = $kb$identity.osnova-sissifikacii.tri-komponenta$kb$
ON CONFLICT DO NOTHING;

-- identity.otlichiya-muzhchina-sissi.vektor-voli
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.otlichiya-muzhchina-sissi.vektor-voli$kb$, t.id, $kb$concept$kb$, $kb$Отличие в векторе воли, а не в биологии$kb$, $kb$Главное различие — направленность сознания, а не физиология.$kb$, $kb$Отличие мужчины от сисси лежит не в биологии, а в векторе воли и интенции — направленности сознания.

Это переход от активного субъекта к эстетизированному объекту. Именно поэтому внешние признаки вторичны: они лишь проявляют уже изменившийся вектор.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 5, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$2$kb$
FROM public.kb_topics t WHERE t.code = $kb$otlichiya-muzhchina-sissi$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.otlichiya-muzhchina-sissi.vektor-voli$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$2. Что отличает мужчину от сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.vektor-voli$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$bazovoe$kb$, $kb$bazovoe$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.vektor-voli$kb$ AND tg.code = $kb$bazovoe$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.otlichiya-muzhchina-sissi.vektor-voli$kb$ AND b.code = $kb$identity.otlichiya-muzhchina-sissi.muzhskoy-vektor$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.otlichiya-muzhchina-sissi.vektor-voli$kb$ AND b.code = $kb$identity.otlichiya-muzhchina-sissi.vektor-sissi$kb$
ON CONFLICT DO NOTHING;

-- identity.otlichiya-muzhchina-sissi.muzhskoy-vektor
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.otlichiya-muzhchina-sissi.muzhskoy-vektor$kb$, t.id, $kb$concept$kb$, $kb$Мужской вектор: вовне$kb$, $kb$Действие, экспансия, результат, сила и автономность.$kb$, $kb$Мужской вектор направлен вовне: действие, экспансия, доминирование, изменение мира и контроль над средой.

Ориентация — на результат, защиту и ответственность. Тело воспринимается как инструмент для достижения целей, одежда — как униформа. Ценность — в силе, статусе и способности влиять.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$2$kb$
FROM public.kb_topics t WHERE t.code = $kb$otlichiya-muzhchina-sissi$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.otlichiya-muzhchina-sissi.muzhskoy-vektor$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$2. Что отличает мужчину от сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.muzhskoy-vektor$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$bazovoe$kb$, $kb$bazovoe$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.muzhskoy-vektor$kb$ AND tg.code = $kb$bazovoe$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.otlichiya-muzhchina-sissi.muzhskoy-vektor$kb$ AND b.code = $kb$identity.otlichiya-muzhchina-sissi.vektor-voli$kb$
ON CONFLICT DO NOTHING;

-- identity.otlichiya-muzhchina-sissi.vektor-sissi
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.otlichiya-muzhchina-sissi.vektor-sissi$kb$, t.id, $kb$concept$kb$, $kb$Вектор сисси: внутрь и на служение$kb$, $kb$Созерцание, украшение, подчинение, процесс и эстетика.$kb$, $kb$Вектор сисси направлен внутрь и на служение: созерцание, украшение, подчинение, восприятие и адаптация под чужую волю.

Ориентация — на процесс, эстетику и контроль внутреннего состояния. Тело становится проектом для созерцания и служения, одежда — продолжением сущности. Ценность — в хрупкости, чистоте и способности радовать глаз.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$2$kb$
FROM public.kb_topics t WHERE t.code = $kb$otlichiya-muzhchina-sissi$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.otlichiya-muzhchina-sissi.vektor-sissi$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$2. Что отличает мужчину от сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.vektor-sissi$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$bazovoe$kb$, $kb$bazovoe$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.vektor-sissi$kb$ AND tg.code = $kb$bazovoe$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.otlichiya-muzhchina-sissi.vektor-sissi$kb$ AND b.code = $kb$identity.otlichiya-muzhchina-sissi.vektor-voli$kb$
ON CONFLICT DO NOTHING;

-- identity.otlichiya-muzhchina-sissi.delaet-vs-yavlyaetsya
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.otlichiya-muzhchina-sissi.delaet-vs-yavlyaetsya$kb$, t.id, $kb$concept$kb$, $kb$«Делает» против «является»$kb$, $kb$Мужчина транслирует действие, сисси — присутствие.$kb$, $kb$Мужчина транслирует «я действую», сисси — «я существую, чтобы радовать глаз и подчиняться».

Это различие удобно как тест: в описании себя и своих мотивов мужчина говорит глаголами действия, сисси — глаголами состояния и служения.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$2$kb$
FROM public.kb_topics t WHERE t.code = $kb$otlichiya-muzhchina-sissi$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.otlichiya-muzhchina-sissi.delaet-vs-yavlyaetsya$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$2. Что отличает мужчину от сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.delaet-vs-yavlyaetsya$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$bazovoe$kb$, $kb$bazovoe$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.delaet-vs-yavlyaetsya$kb$ AND tg.code = $kb$bazovoe$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.otlichiya-muzhchina-sissi.delaet-vs-yavlyaetsya$kb$ AND b.code = $kb$identity.otlichiya-muzhchina-sissi.muzhskoy-vektor$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.otlichiya-muzhchina-sissi.delaet-vs-yavlyaetsya$kb$ AND b.code = $kb$identity.otlichiya-muzhchina-sissi.vektor-sissi$kb$
ON CONFLICT DO NOTHING;

-- identity.otlichiya-muzhchina-sissi.telo-i-odezhda
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.otlichiya-muzhchina-sissi.telo-i-odezhda$kb$, t.id, $kb$concept$kb$, $kb$Тело и одежда: инструмент или сущность$kb$, $kb$У мужчины тело — инструмент, у сисси — проект.$kb$, $kb$У мужчины тело — инструмент для достижения целей, одежда — униформа.

У сисси тело — проект для созерцания и служения, одежда — продолжение сущности. Отсюда разное отношение к уходу: обслуживание инструмента против оформления образа.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$2$kb$
FROM public.kb_topics t WHERE t.code = $kb$otlichiya-muzhchina-sissi$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.otlichiya-muzhchina-sissi.telo-i-odezhda$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$2. Что отличает мужчину от сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.telo-i-odezhda$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$bazovoe$kb$, $kb$bazovoe$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.telo-i-odezhda$kb$ AND tg.code = $kb$bazovoe$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$estetika$kb$, $kb$estetika$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.telo-i-odezhda$kb$ AND tg.code = $kb$estetika$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.otlichiya-muzhchina-sissi.telo-i-odezhda$kb$ AND b.code = $kb$identity.otlichiya-muzhchina-sissi.vektor-voli$kb$
ON CONFLICT DO NOTHING;

-- identity.otlichiya-muzhchina-sissi.otkaz-ot-ego
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.otlichiya-muzhchina-sissi.otkaz-ot-ego$kb$, t.id, $kb$concept$kb$, $kb$Отказ от эго и срастание маски$kb$, $kb$Маска перестаёт быть маской и становится единственной реальностью.$kb$, $kb$Ключевой сдвиг — отказ от эго: маска «прирастает к лицу» и становится единственной реальностью.

Это не потеря себя, а замена одной идентичности другой, с иной системой ценностей: не сила и статус, а хрупкость, чистота и способность радовать глаз.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$2$kb$
FROM public.kb_topics t WHERE t.code = $kb$otlichiya-muzhchina-sissi$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.otlichiya-muzhchina-sissi.otkaz-ot-ego$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$2. Что отличает мужчину от сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.otkaz-ot-ego$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$bazovoe$kb$, $kb$bazovoe$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.otkaz-ot-ego$kb$ AND tg.code = $kb$bazovoe$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$psihologiya$kb$, $kb$psihologiya$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.otlichiya-muzhchina-sissi.otkaz-ot-ego$kb$ AND tg.code = $kb$psihologiya$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.otlichiya-muzhchina-sissi.otkaz-ot-ego$kb$ AND b.code = $kb$identity.markery-uspekha.prinyatie$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.otlichiya-muzhchina-sissi.otkaz-ot-ego$kb$ AND b.code = $kb$identity.zavershenie-processa.maska$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.avtomatizm
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.avtomatizm$kb$, t.id, $kb$marker$kb$, $kb$Успех — автоматизм, а не маскарад$kb$, $kb$Женская модель поведения становится единственным естественным способом существования.$kb$, $kb$Успех измеряется не внешним маскарадом, а переходом к автоматизму внутренних реакций.

Пока поведение требует волевого усилия, это роль. Когда реакция запускается сама, без решения и контроля, — это уже изменение. Поэтому все маркеры ниже проверяются на автоматизм, а не на демонстрацию.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 5, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.avtomatizm$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.avtomatizm$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.avtomatizm$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$bazovoe$kb$, $kb$bazovoe$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.avtomatizm$kb$ AND tg.code = $kb$bazovoe$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.avtomatizm$kb$ AND b.code = $kb$identity.markery-uspekha.komfort$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.avtomatizm$kb$ AND b.code = $kb$identity.zavershenie-processa.avtomatizm$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.komfort
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.komfort$kb$, t.id, $kb$marker$kb$, $kb$Комфорт в женской роли$kb$, $kb$Неловкость в мужской одежде и чувство защищённости в подчинённой позиции.$kb$, $kb$Первый устойчивый маркер — психологический комфорт в женской роли: неловкость в мужской одежде, чувство защищённости в подчинённом положении, освобождение от «маскулинного контракта».

Проверка: мужская вещь вызывает физический дискомфорт, а не нейтральное «нормально».$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.komfort$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.komfort$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.komfort$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.komfort$kb$ AND b.code = $kb$identity.markery-uspekha.avtomatizm$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.samoidentifikaciya
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.samoidentifikaciya$kb$, t.id, $kb$marker$kb$, $kb$Изменение самоидентификации$kb$, $kb$Внутренний монолог от женского лица и женский род в самоописании.$kb$, $kb$Маркер — смена самоидентификации: внутренний монолог идёт от женского лица, отклик на женское имя становится автоматическим, в самоописании появляется женский род.

Это проявляется в бытовых мелочах: как человек формулирует мысли про себя, как реагирует на обращение, какие слова использует первыми.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.samoidentifikaciya$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.samoidentifikaciya$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.samoidentifikaciya$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$psihologiya$kb$, $kb$psihologiya$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.samoidentifikaciya$kb$ AND tg.code = $kb$psihologiya$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.samoidentifikaciya$kb$ AND b.code = $kb$identity.markery-uspekha.avtomatizm$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.emocionalnost
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.emocionalnost$kb$, t.id, $kb$marker$kb$, $kb$Эмоциональная открытость и лабильность$kb$, $kb$Слёзы, восторженность и чувствительность к критике вместо стоицизма.$kb$, $kb$Разрешение себе слабость, слёзы, восторженность и сентиментальность — уход от стоицизма «мужчины не плачут».

Рядом стоит лабильность: обидчивость, чувствительность к критике и похвале, способность искренне радоваться мелочам. Оба признака работают только вместе — открытость без чувствительности выглядит как игра.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.emocionalnost$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.emocionalnost$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.emocionalnost$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$psihologiya$kb$, $kb$psihologiya$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.emocionalnost$kb$ AND tg.code = $kb$psihologiya$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.emocionalnost$kb$ AND b.code = $kb$identity.markery-uspekha.samoidentifikaciya$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.utrata-iniciativy
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.utrata-iniciativy$kb$, t.id, $kb$marker$kb$, $kb$Утрата инициативы$kb$, $kb$Решения без одобрения даются тяжело, самостоятельность ощущается как бремя.$kb$, $kb$Маркер — децизиофобия: нежелание и неспособность принимать важные решения без одобрения доминанта.

Самостоятельность воспринимается не как свобода, а как бремя и риск ошибки. В быту это выглядит как постоянные уточнения: «а можно?», «а как правильно?».$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.utrata-iniciativy$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.utrata-iniciativy$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.utrata-iniciativy$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$povedenie$kb$, $kb$povedenie$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.utrata-iniciativy$kb$ AND tg.code = $kb$povedenie$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.utrata-iniciativy$kb$ AND b.code = $kb$identity.markery-uspekha.zavisimost-ot-odobreniya$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.zavisimost-ot-odobreniya
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.zavisimost-ot-odobreniya$kb$, t.id, $kb$marker$kb$, $kb$Зависимость от одобрения$kb$, $kb$Самооценка строится на внешней оценке внешности и послушания.$kb$, $kb$Самооценка напрямую зависит от внешней оценки внешности и послушания, а похвала доминанта становится высшей наградой.

Побочный эффект — резкая реакция на нейтральные замечания: они переживаются как потеря статуса, а не как информация.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.zavisimost-ot-odobreniya$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.zavisimost-ot-odobreniya$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.zavisimost-ot-odobreniya$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$psihologiya$kb$, $kb$psihologiya$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.zavisimost-ot-odobreniya$kb$ AND tg.code = $kb$psihologiya$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.zavisimost-ot-odobreniya$kb$ AND b.code = $kb$identity.markery-uspekha.utrata-iniciativy$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.interiorizaciya
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.interiorizaciya$kb$, t.id, $kb$marker$kb$, $kb$Интериоризация подчинения$kb$, $kb$Мышление категориями желаний другого вместо собственного эго.$kb$, $kb$Мышление перестраивается на категории «желаний другого»: от эгоцентрического сознания к обслуживающему.

Практический признак — человек сначала спрашивает, чего хочет партнёр, и только потом замечает собственные предпочтения. Это не подавление желаний, а смена точки отсчёта.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.interiorizaciya$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.interiorizaciya$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.interiorizaciya$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$psihologiya$kb$, $kb$psihologiya$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.interiorizaciya$kb$ AND tg.code = $kb$psihologiya$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.interiorizaciya$kb$ AND b.code = $kb$identity.obraz-evgenii.empatiya$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.prinyatie
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.prinyatie$kb$, t.id, $kb$marker$kb$, $kb$Принятие идентичности без сожалений$kb$, $kb$Нет внутреннего конфликта и тоски по прошлой жизни.$kb$, $kb$Полное принятие новой идентичности без сожалений о прошлой жизни и без внутреннего конфликта.

Это финальный психологический маркер: прошлое не идеализируется, не вызывает тоски и не делит человека на «до» и «после».$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.prinyatie$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.prinyatie$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.prinyatie$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$psihologiya$kb$, $kb$psihologiya$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.prinyatie$kb$ AND tg.code = $kb$psihologiya$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.prinyatie$kb$ AND b.code = $kb$identity.markery-uspekha.proshloe$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.prinyatie$kb$ AND b.code = $kb$identity.zavershenie-processa.opredelenie$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.vzglyad
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.vzglyad$kb$, t.id, $kb$marker$kb$, $kb$Утрата мужского взгляда$kb$, $kb$Мягкость и кокетство вместо оценивающего взгляда.$kb$, $kb$Агрессивный и оценивающий взгляд сменяется мягкостью, покорностью и кокетством.

Появляется привычка опускать глаза и смотреть снизу вверх. Это один из самых заметных внешних маркеров, потому что меняется не выражение лица, а сама оптика контакта.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.vzglyad$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.vzglyad$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.vzglyad$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$povedenie$kb$, $kb$povedenie$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.vzglyad$kb$ AND tg.code = $kb$povedenie$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.vzglyad$kb$ AND b.code = $kb$identity.markery-uspekha.sensorika$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.telo
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.telo$kb$, t.id, $kb$marker$kb$, $kb$Соматические изменения$kb$, $kb$Мягкость тела, плавность движений и растяжка вместо силы.$kb$, $kb$Физиологические изменения: мягкость тела, плавность движений, отказ от тяжёлых силовых тренировок в пользу растяжки, улучшение осанки.

Это не про внешнюю форму, а про характер движения — резкость заменяется текучестью, а поза становится собранной без напряжения.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.telo$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.telo$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.telo$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$telo$kb$, $kb$telo$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.telo$kb$ AND tg.code = $kb$telo$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.telo$kb$ AND b.code = $kb$identity.obraz-evgenii.osanka$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.sensorika
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.sensorika$kb$, t.id, $kb$marker$kb$, $kb$Сенсорная гиперчувствительность$kb$, $kb$Ткани и запахи начинают вызывать физическую реакцию.$kb$, $kb$Повышенная чувствительность к тканям (шёлк, кружево, капрон) и запахам; физическое отторжение грубых тканей, мужского парфюма и щетины.

Показатель меняется от «не нравится» до телесной реакции. Это делает сенсорику надёжным маркером: её трудно имитировать.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.sensorika$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.sensorika$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.sensorika$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$telo$kb$, $kb$telo$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.sensorika$kb$ AND tg.code = $kb$telo$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.sensorika$kb$ AND b.code = $kb$identity.markery-uspekha.somatizaciya$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.somatizaciya
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.somatizaciya$kb$, t.id, $kb$marker$kb$, $kb$Соматизация роли$kb$, $kb$Мужские атрибуты вызывают физическое отторжение.$kb$, $kb$Реакция на мужские атрибуты становится физической: тошнота от мужского парфюма, раздражение от грубой ткани.

Соматизация отличается от сенсорной чувствительности тем, что тело реагирует на символ, а не на материал: важен не запах сам по себе, а его «мужское» значение.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.somatizaciya$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.somatizaciya$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.somatizaciya$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$telo$kb$, $kb$telo$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.somatizaciya$kb$ AND tg.code = $kb$telo$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.somatizaciya$kb$ AND b.code = $kb$identity.markery-uspekha.sensorika$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.prostranstvo
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.prostranstvo$kb$, t.id, $kb$marker$kb$, $kb$Пространственная минимизация$kb$, $kb$Автоматическое сжатие позы и минимум занимаемого места.$kb$, $kb$Автоматическое «сжимание»: скрещённые лодыжки и колени, прижатые локти, мелкие шаги, минимум занимаемого места.

Это телесный аналог подчинения: тело перестаёт расширяться в пространстве и занимает меньше, чем могло бы.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.prostranstvo$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.prostranstvo$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.prostranstvo$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$povedenie$kb$, $kb$povedenie$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.prostranstvo$kb$ AND tg.code = $kb$povedenie$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.prostranstvo$kb$ AND b.code = $kb$identity.obraz-evgenii.osanka$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.estetika
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.estetika$kb$, t.id, $kb$marker$kb$, $kb$Эстетическая одержимость$kb$, $kb$Интерес к моде и косметике вытесняет мужские достижения.$kb$, $kb$Искренний интерес к моде, косметике и тканям; выбор помады становится важнее мужских достижений; появляется стремление к совершенству образа.

Маркер считается зрелым, когда эстетика интересует не как повод для разговора, а как ежедневная работа.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.estetika$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.estetika$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.estetika$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$estetika$kb$, $kb$estetika$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.estetika$kb$ AND tg.code = $kb$estetika$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.estetika$kb$ AND b.code = $kb$identity.obraz-evgenii.vkus$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.golos
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.golos$kb$, t.id, $kb$marker$kb$, $kb$Речевая и вокальная перестройка$kb$, $kb$Тембр, мелодика и лексика меняются вместе с ролью.$kb$, $kb$Голос — отдельный маркер: меняются тембр, мелодика, громкость и лексика. Подробно техника разобрана в разделе 6 «Обязательные женские навыки».

Здесь важно зафиксировать связь: голос меняется не сам по себе, а вслед за сменой роли, и часто отстаёт от остальных маркеров.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.golos$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.golos$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.golos$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$golos$kb$, $kb$golos$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.golos$kb$ AND tg.code = $kb$golos$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.golos$kb$ AND b.code = $kb$identity.markery-uspekha.emocionalnost$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.socialnost
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.socialnost$kb$, t.id, $kb$marker$kb$, $kb$Бытовая исполнительность и социальная пластичность$kb$, $kb$Служение приносит удовольствие, роль держится без иронии.$kb$, $kb$Бытовая исполнительность: «традиционно женские» обязанности приносят удовольствие и воспринимаются как служение, а не повинность.

Рядом — социальная пластичность: полное погружение в образ без иронии и сомнений, гибкая адаптация роли к разным контекстам.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.socialnost$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.socialnost$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.socialnost$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$povedenie$kb$, $kb$povedenie$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.socialnost$kb$ AND tg.code = $kb$povedenie$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.socialnost$kb$ AND b.code = $kb$identity.obraz-evgenii.ispolnitelnost$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.ambicii
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.ambicii$kb$, t.id, $kb$marker$kb$, $kb$Утрата конкурентности$kb$, $kb$Карьера, спорт и финансы перестают быть полем борьбы.$kb$, $kb$Конкурентность и амбициозность в мужских сферах — карьера, спорт, финансы — угасают и заменяются стремлением к гармонии и удовлетворению потребностей доминанта.

Это не потеря трудоспособности: меняется мотив, а не способность.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.ambicii$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.ambicii$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.ambicii$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$povedenie$kb$, $kb$povedenie$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.ambicii$kb$ AND tg.code = $kb$povedenie$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.ambicii$kb$ AND b.code = $kb$identity.markery-uspekha.interiorizaciya$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.proshloe
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.proshloe$kb$, t.id, $kb$marker$kb$, $kb$Фрагментация прошлого$kb$, $kb$Мужское прошлое воспринимается как чужая история.$kb$, $kb$«Мужское прошлое» воспринимается как чужая, скучная или неприятная история; прошлые мужские достижения обесцениваются.

Это отличается от вытеснения: воспоминания доступны, но не присваиваются — человек говорит о них в третьем лице или с недоумением.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.proshloe$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.proshloe$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.proshloe$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$psihologiya$kb$, $kb$psihologiya$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.proshloe$kb$ AND tg.code = $kb$psihologiya$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.proshloe$kb$ AND b.code = $kb$identity.markery-uspekha.prinyatie$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.erotika
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.erotika$kb$, t.id, $kb$marker$kb$, $kb$Эротическая переориентация$kb$, $kb$Источник возбуждения — собственная феминизация и признание доминанта.$kb$, $kb$Основной источник возбуждения — собственная феминизация и признание со стороны доминирующей фигуры.

Традиционное мужское сексуальное поведение подавляется, принимается пассивная и рецептивная роль. Возбуждение связывается с уязвимостью, зависимостью и подчинением.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.erotika$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.erotika$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.erotika$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$psihologiya$kb$, $kb$psihologiya$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.erotika$kb$ AND tg.code = $kb$psihologiya$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.erotika$kb$ AND b.code = $kb$identity.markery-uspekha.zavisimost-ot-odobreniya$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.cifrovoy-sled
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.cifrovoy-sled$kb$, t.id, $kb$marker$kb$, $kb$Цифровой след$kb$, $kb$Женские никнеймы, подписки и дневник от женского лица.$kb$, $kb$Женские никнеймы и аватары, подписки на бьюти- и кулинарные каналы, дневник от женского лица.

Цифровой след удобен как объективный маркер: он накапливается сам, без специальных усилий, и показывает повседневные приоритеты лучше самоотчёта.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 2, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.cifrovoy-sled$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.cifrovoy-sled$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.cifrovoy-sled$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$povedenie$kb$, $kb$povedenie$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.cifrovoy-sled$kb$ AND tg.code = $kb$povedenie$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.cifrovoy-sled$kb$ AND b.code = $kb$identity.markery-uspekha.samoidentifikaciya$kb$
ON CONFLICT DO NOTHING;

-- identity.markery-uspekha.gnezdovanie
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.markery-uspekha.gnezdovanie$kb$, t.id, $kb$marker$kb$, $kb$Гнездование$kb$, $kb$Внимание к эстетике дома: мягкие вещи, свечи, декор.$kb$, $kb$Повышенное внимание к эстетике дома: мягкие и «милые» вещи, ароматические свечи, элементы декора.

Это продолжение эстетической одержимости в бытовом пространстве: среда начинает оформляться под роль, а не под функцию.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 2, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$3$kb$
FROM public.kb_topics t WHERE t.code = $kb$markery-uspekha$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.markery-uspekha.gnezdovanie$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$3. Признаки успешной трансформации$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.markery-uspekha.gnezdovanie$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.gnezdovanie$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$estetika$kb$, $kb$estetika$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.markery-uspekha.gnezdovanie$kb$ AND tg.code = $kb$estetika$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.markery-uspekha.gnezdovanie$kb$ AND b.code = $kb$identity.markery-uspekha.estetika$kb$
ON CONFLICT DO NOTHING;

-- identity.obraz-evgenii.arhetip
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.obraz-evgenii.arhetip$kb$, t.id, $kb$concept$kb$, $kb$Архетип «Евгении»$kb$, $kb$Утончённая и воспитанная особа, а не «дешёвая кукла».$kb$, $kb$Имя «Евгения» задаёт стиль: не «дешёвая кукла», а утончённая, воспитанная и безупречно исполнительная особа.

Это архетип грации и покорности — ориентир, по которому проверяются качества ниже. Важно, что он задаёт верхнюю планку, а не минимальный набор.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 5, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$5$kb$
FROM public.kb_topics t WHERE t.code = $kb$obraz-evgenii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.obraz-evgenii.arhetip$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$5. Качества и черты идеальной сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.obraz-evgenii.arhetip$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$obraz$kb$, $kb$obraz$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.arhetip$kb$ AND tg.code = $kb$obraz$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.arhetip$kb$ AND b.code = $kb$identity.obraz-evgenii.pokornost$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.arhetip$kb$ AND b.code = $kb$identity.obraz-evgenii.vkus$kb$
ON CONFLICT DO NOTHING;

-- identity.obraz-evgenii.pokornost
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.obraz-evgenii.pokornost$kb$, t.id, $kb$concept$kb$, $kb$Покорность и кротость$kb$, $kb$Готовность уступать и сглаживать углы без внутренней обиды.$kb$, $kb$Покорность проявляется как готовность уступать, сглаживать углы и подстраиваться без внутренней обиды.

Ключевое слово — «без обиды»: внешнее согласие с внутренним сопротивлением создаёт накопление и срывы, а не качество.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$5$kb$
FROM public.kb_topics t WHERE t.code = $kb$obraz-evgenii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.obraz-evgenii.pokornost$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$5. Качества и черты идеальной сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.obraz-evgenii.pokornost$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$obraz$kb$, $kb$obraz$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.pokornost$kb$ AND tg.code = $kb$obraz$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$psihologiya$kb$, $kb$psihologiya$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.pokornost$kb$ AND tg.code = $kb$psihologiya$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.pokornost$kb$ AND b.code = $kb$identity.obraz-evgenii.ispolnitelnost$kb$
ON CONFLICT DO NOTHING;

-- identity.obraz-evgenii.ispolnitelnost
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.obraz-evgenii.ispolnitelnost$kb$, t.id, $kb$skill$kb$, $kb$Безупречная исполнительность$kb$, $kb$Поручение воспринимается как возможность проявить полезность.$kb$, $kb$Любое поручение воспринимается как возможность проявить полезность и преданность и выполняется с кроткой улыбкой.

Проверка качества — не скорость, а отсутствие торга: нет «почему я», есть «как лучше».$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$5$kb$
FROM public.kb_topics t WHERE t.code = $kb$obraz-evgenii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.obraz-evgenii.ispolnitelnost$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$5. Качества и черты идеальной сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.obraz-evgenii.ispolnitelnost$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$obraz$kb$, $kb$obraz$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.ispolnitelnost$kb$ AND tg.code = $kb$obraz$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$navyk$kb$, $kb$navyk$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.ispolnitelnost$kb$ AND tg.code = $kb$navyk$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.ispolnitelnost$kb$ AND b.code = $kb$identity.obraz-evgenii.pokornost$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.ispolnitelnost$kb$ AND b.code = $kb$identity.markery-uspekha.socialnost$kb$
ON CONFLICT DO NOTHING;

-- identity.obraz-evgenii.empatiya
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.obraz-evgenii.empatiya$kb$, t.id, $kb$skill$kb$, $kb$Эмпатия и предвосхищение$kb$, $kb$Чувствовать настроение без слов и предугадывать желания.$kb$, $kb$Умение чувствовать настроение партнёра без слов и предвосхищать его желания.

Это навык наблюдения: внимание к мимике, паузам, темпу речи и бытовым деталям. Он тренируется вопросами «что сейчас нужно» до того, как об этом попросили.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$5$kb$
FROM public.kb_topics t WHERE t.code = $kb$obraz-evgenii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.obraz-evgenii.empatiya$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$5. Качества и черты идеальной сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.obraz-evgenii.empatiya$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$obraz$kb$, $kb$obraz$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.empatiya$kb$ AND tg.code = $kb$obraz$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$navyk$kb$, $kb$navyk$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.empatiya$kb$ AND tg.code = $kb$navyk$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.empatiya$kb$ AND b.code = $kb$identity.markery-uspekha.interiorizaciya$kb$
ON CONFLICT DO NOTHING;

-- identity.obraz-evgenii.koketstvo
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.obraz-evgenii.koketstvo$kb$, t.id, $kb$skill$kb$, $kb$Кокетство и уязвимость$kb$, $kb$Лёгкое привлечение внимания и демонстрация хрупкости.$kb$, $kb$Кокетство — лёгкое привлечение внимания улыбкой, взглядом, полунамёками, поправлением волос. Рядом — уязвимость: демонстрация хрупкости, вызывающая желание опекать.

Оба элемента работают в дозировке: избыток превращает образ в карикатуру, недостаток — в незаметность.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$5$kb$
FROM public.kb_topics t WHERE t.code = $kb$obraz-evgenii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.obraz-evgenii.koketstvo$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$5. Качества и черты идеальной сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.obraz-evgenii.koketstvo$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$obraz$kb$, $kb$obraz$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.koketstvo$kb$ AND tg.code = $kb$obraz$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$navyk$kb$, $kb$navyk$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.koketstvo$kb$ AND tg.code = $kb$navyk$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.koketstvo$kb$ AND b.code = $kb$identity.markery-uspekha.vzglyad$kb$
ON CONFLICT DO NOTHING;

-- identity.obraz-evgenii.vkus
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.obraz-evgenii.vkus$kb$, t.id, $kb$skill$kb$, $kb$Эстетическая чуткость и чувство меры$kb$, $kb$Оттенки, текстуры и разница между костюмом и образом жизни.$kb$, $kb$Развитый вкус и чувство меры: замечает оттенки цветов, текстуры тканей, пылинку на пиджаке.

Сюда же входит понимание разницы между «костюмом для ролевых игр» и «образом жизни»: макияж безупречен, но не криклив, элегантность сдержанная.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$5$kb$
FROM public.kb_topics t WHERE t.code = $kb$obraz-evgenii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.obraz-evgenii.vkus$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$5. Качества и черты идеальной сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.obraz-evgenii.vkus$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$obraz$kb$, $kb$obraz$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.vkus$kb$ AND tg.code = $kb$obraz$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$estetika$kb$, $kb$estetika$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.vkus$kb$ AND tg.code = $kb$estetika$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.vkus$kb$ AND b.code = $kb$identity.markery-uspekha.estetika$kb$
ON CONFLICT DO NOTHING;

-- identity.obraz-evgenii.skromnost
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.obraz-evgenii.skromnost$kb$, t.id, $kb$concept$kb$, $kb$Интеллектуальное смирение и стыдливость$kb$, $kb$Ум работает на предвосхищение, а не на спор; невинность сохраняется.$kb$, $kb$Интеллектуальное смирение: умна, но использует ум, чтобы предвосхищать желания доминанта, а не для споров.

Стыдливость сохраняет налёт невинности и смущаемости — контраст с фетишной ролью. Оба качества дают объём образу и отличают его от карикатуры.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$5$kb$
FROM public.kb_topics t WHERE t.code = $kb$obraz-evgenii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.obraz-evgenii.skromnost$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$5. Качества и черты идеальной сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.obraz-evgenii.skromnost$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$obraz$kb$, $kb$obraz$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.skromnost$kb$ AND tg.code = $kb$obraz$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$psihologiya$kb$, $kb$psihologiya$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.skromnost$kb$ AND tg.code = $kb$psihologiya$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.skromnost$kb$ AND b.code = $kb$identity.obraz-evgenii.arhetip$kb$
ON CONFLICT DO NOTHING;

-- identity.obraz-evgenii.postoyanstvo
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.obraz-evgenii.postoyanstvo$kb$, t.id, $kb$concept$kb$, $kb$Постоянство как сущность$kb$, $kb$Женственность не включается по расписанию, а держится в мелочах.$kb$, $kb$Женственность не «включается» по расписанию — это сущность даже в мелочах: от манеры держать чашку до тембра голоса.

Именно постоянство отличает образ жизни от ролевой игры: в игре есть вход и выход, здесь выхода нет.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$5$kb$
FROM public.kb_topics t WHERE t.code = $kb$obraz-evgenii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.obraz-evgenii.postoyanstvo$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$5. Качества и черты идеальной сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.obraz-evgenii.postoyanstvo$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$obraz$kb$, $kb$obraz$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.postoyanstvo$kb$ AND tg.code = $kb$obraz$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.postoyanstvo$kb$ AND b.code = $kb$identity.markery-uspekha.avtomatizm$kb$
ON CONFLICT DO NOTHING;

-- identity.obraz-evgenii.takt
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.obraz-evgenii.takt$kb$, t.id, $kb$skill$kb$, $kb$Тактичность$kb$, $kb$Вовремя исчезнуть и появиться по запросу, не подрывая авторитет.$kb$, $kb$Умение вовремя исчезнуть, если не нужна, и появиться по малейшему запросу.

Никогда не спорит и не подрывает авторитет доминанта публично. Тактичность — это управление присутствием, а не молчание.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$5$kb$
FROM public.kb_topics t WHERE t.code = $kb$obraz-evgenii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.obraz-evgenii.takt$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$5. Качества и черты идеальной сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.obraz-evgenii.takt$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$obraz$kb$, $kb$obraz$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.takt$kb$ AND tg.code = $kb$obraz$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$navyk$kb$, $kb$navyk$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.takt$kb$ AND tg.code = $kb$navyk$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.takt$kb$ AND b.code = $kb$identity.obraz-evgenii.empatiya$kb$
ON CONFLICT DO NOTHING;

-- identity.obraz-evgenii.osanka
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.obraz-evgenii.osanka$kb$, t.id, $kb$skill$kb$, $kb$Грация и осанка$kb$, $kb$Колени вместе, плечи опущены, подбородок под контролем.$kb$, $kb$Осанка держится на трёх точках контроля: колени вместе, плечи опущены и отведены назад, подбородок под контролем.

Грациозность — это не замедленность, а отсутствие лишних движений. Тренируется бытовыми действиями: сесть, встать, подать предмет.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$5$kb$
FROM public.kb_topics t WHERE t.code = $kb$obraz-evgenii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.obraz-evgenii.osanka$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$5. Качества и черты идеальной сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.obraz-evgenii.osanka$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$obraz$kb$, $kb$obraz$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.osanka$kb$ AND tg.code = $kb$obraz$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$navyk$kb$, $kb$navyk$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.osanka$kb$ AND tg.code = $kb$navyk$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.osanka$kb$ AND b.code = $kb$identity.markery-uspekha.prostranstvo$kb$
ON CONFLICT DO NOTHING;

-- identity.obraz-evgenii.vernost
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.obraz-evgenii.vernost$kb$, t.id, $kb$concept$kb$, $kb$Преданность и благодарность$kb$, $kb$Полная эмоциональная привязанность и умение ценить заботу.$kb$, $kb$Преданность и верность доминирующей фигуре: полная эмоциональная привязанность к тому, кому принадлежит.

Рядом — благодарность: искреннее умение ценить заботу, даже строгий контроль, и постоянно её проговаривать.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$5$kb$
FROM public.kb_topics t WHERE t.code = $kb$obraz-evgenii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.obraz-evgenii.vernost$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$5. Качества и черты идеальной сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.obraz-evgenii.vernost$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$obraz$kb$, $kb$obraz$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.vernost$kb$ AND tg.code = $kb$obraz$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.vernost$kb$ AND b.code = $kb$identity.obraz-evgenii.zavisimost$kb$
ON CONFLICT DO NOTHING;

-- identity.obraz-evgenii.ornament
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.obraz-evgenii.ornament$kb$, t.id, $kb$concept$kb$, $kb$Ценность украшения$kb$, $kb$Главная ценность — быть красивым объектом восхищения.$kb$, $kb$Осознание, что главная ценность — быть красивым украшением и объектом восхищения, а не самостоятельной социальной единицей.

Это установка, которая меняет мотивацию: усилия направляются на образ и впечатление, а не на автономные достижения.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$5$kb$
FROM public.kb_topics t WHERE t.code = $kb$obraz-evgenii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.obraz-evgenii.ornament$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$5. Качества и черты идеальной сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.obraz-evgenii.ornament$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$obraz$kb$, $kb$obraz$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.ornament$kb$ AND tg.code = $kb$obraz$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$estetika$kb$, $kb$estetika$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.ornament$kb$ AND tg.code = $kb$estetika$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.ornament$kb$ AND b.code = $kb$identity.obraz-evgenii.zavisimost$kb$
ON CONFLICT DO NOTHING;

-- identity.obraz-evgenii.zavisimost
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.obraz-evgenii.zavisimost$kb$, t.id, $kb$concept$kb$, $kb$Зависимость как опора$kb$, $kb$Ценность определяется тем, насколько она хороша для владельца.$kb$, $kb$Зависимость осознаётся как основа: ценность полностью определяется тем, насколько она хороша, красива и послушна для владельца и окружения.

В отличие от бытовой беспомощности, это выбранная конструкция, которая снимает необходимость конкурировать.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$5$kb$
FROM public.kb_topics t WHERE t.code = $kb$obraz-evgenii$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.obraz-evgenii.zavisimost$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$5. Качества и черты идеальной сисси$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.obraz-evgenii.zavisimost$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$obraz$kb$, $kb$obraz$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.zavisimost$kb$ AND tg.code = $kb$obraz$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$psihologiya$kb$, $kb$psihologiya$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.obraz-evgenii.zavisimost$kb$ AND tg.code = $kb$psihologiya$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.obraz-evgenii.zavisimost$kb$ AND b.code = $kb$identity.markery-uspekha.zavisimost-ot-odobreniya$kb$
ON CONFLICT DO NOTHING;

-- identity.zavershenie-processa.opredelenie
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.zavershenie-processa.opredelenie$kb$, t.id, $kb$marker$kb$, $kb$Завершение = исчезновение конфликта$kb$, $kb$Прошлое кажется коротким, странным и неуютным сном.$kb$, $kb$Процесс завершается, когда исчезает внутренний конфликт, а мужское прошлое кажется коротким, странным и неуютным сном.

Это не про внешние достижения, а про отсутствие внутренней борьбы: возвращаться некуда, потому что прежнее состояние больше не переживается как своё.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 5, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$12$kb$
FROM public.kb_topics t WHERE t.code = $kb$zavershenie-processa$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.zavershenie-processa.opredelenie$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$12. Признаки окончательного завершения$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.zavershenie-processa.opredelenie$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$zavershenie$kb$, $kb$zavershenie$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.zavershenie-processa.opredelenie$kb$ AND tg.code = $kb$zavershenie$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.zavershenie-processa.opredelenie$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.zavershenie-processa.opredelenie$kb$ AND b.code = $kb$identity.markery-uspekha.prinyatie$kb$
ON CONFLICT DO NOTHING;

-- identity.zavershenie-processa.avtomatizm
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.zavershenie-processa.avtomatizm$kb$, t.id, $kb$marker$kb$, $kb$Автоматизм жестов и приоритетов$kb$, $kb$Жесты запускаются сами, а новые покупки дают больше радости, чем карьера.$kb$, $kb$Автоматизм: поправляет причёску, когда нервничает; автоматически сжимает колени, когда садится.

Смена приоритетов: покупка новых чулок вызывает больше дофамина, чем карьерные достижения или мужские хобби.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$12$kb$
FROM public.kb_topics t WHERE t.code = $kb$zavershenie-processa$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.zavershenie-processa.avtomatizm$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$12. Признаки окончательного завершения$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.zavershenie-processa.avtomatizm$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$zavershenie$kb$, $kb$zavershenie$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.zavershenie-processa.avtomatizm$kb$ AND tg.code = $kb$zavershenie$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.zavershenie-processa.avtomatizm$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.zavershenie-processa.avtomatizm$kb$ AND b.code = $kb$identity.markery-uspekha.avtomatizm$kb$
ON CONFLICT DO NOTHING;

-- identity.zavershenie-processa.identichnost
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.zavershenie-processa.identichnost$kb$, t.id, $kb$marker$kb$, $kb$Женское имя впереди профессии$kb$, $kb$На вопрос «кто ты?» первым приходит имя и роль, а не статус.$kb$, $kb$Утрата «я» в прежнем смысле: на вопрос «кто ты?» в первую очередь приходит женское имя и роль, а не профессия или социальный статус мужчины.

Это маркер порядка самопрезентации — что человек называет первым, то и является для него основой идентичности.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$12$kb$
FROM public.kb_topics t WHERE t.code = $kb$zavershenie-processa$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.zavershenie-processa.identichnost$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$12. Признаки окончательного завершения$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.zavershenie-processa.identichnost$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$zavershenie$kb$, $kb$zavershenie$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.zavershenie-processa.identichnost$kb$ AND tg.code = $kb$zavershenie$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.zavershenie-processa.identichnost$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.zavershenie-processa.identichnost$kb$ AND b.code = $kb$identity.zavershenie-processa.maska$kb$
ON CONFLICT DO NOTHING;

-- identity.zavershenie-processa.protest
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.zavershenie-processa.protest$kb$, t.id, $kb$marker$kb$, $kb$Протест на мужскую инициативу$kb$, $kb$Агрессия и инициатива вызывают внутреннее отторжение.$kb$, $kb$Любое проявление мужской агрессии или инициативы вызывает внутренний протест.

Это отличается от сознательного запрета: реакция возникает до решения, на уровне ощущения. Именно поэтому маркер считается финальным.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 3, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$12$kb$
FROM public.kb_topics t WHERE t.code = $kb$zavershenie-processa$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.zavershenie-processa.protest$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$12. Признаки окончательного завершения$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.zavershenie-processa.protest$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$zavershenie$kb$, $kb$zavershenie$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.zavershenie-processa.protest$kb$ AND tg.code = $kb$zavershenie$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.zavershenie-processa.protest$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.zavershenie-processa.protest$kb$ AND b.code = $kb$identity.markery-uspekha.somatizaciya$kb$
ON CONFLICT DO NOTHING;

-- identity.zavershenie-processa.pokoy
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.zavershenie-processa.pokoy$kb$, t.id, $kb$marker$kb$, $kb$Медитативный покой и невозможность возврата$kb$, $kb$Роль даёт глубокий покой, а возврат к прежнему поведению — дискомфорт.$kb$, $kb$Жизнь в роли покорной и красивой спутницы приносит ощущение глубокого, почти медитативного покоя.

При попытке вернуться к прежнему поведению возникает дискомфорт: человек не может представить себя в мужской роли. Это и есть критерий необратимости.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 4, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$12$kb$
FROM public.kb_topics t WHERE t.code = $kb$zavershenie-processa$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.zavershenie-processa.pokoy$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$12. Признаки окончательного завершения$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.zavershenie-processa.pokoy$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$zavershenie$kb$, $kb$zavershenie$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.zavershenie-processa.pokoy$kb$ AND tg.code = $kb$zavershenie$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.zavershenie-processa.pokoy$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.zavershenie-processa.pokoy$kb$ AND b.code = $kb$identity.zavershenie-processa.opredelenie$kb$
ON CONFLICT DO NOTHING;

-- identity.zavershenie-processa.maska
INSERT INTO public.kb_notes
    (code, topic_id, type, title, summary, body_md, status, visibility, importance, source_doc, source_section)
SELECT $kb$identity.zavershenie-processa.maska$kb$, t.id, $kb$marker$kb$, $kb$Маска приросла к лицу$kb$, $kb$То, что требовало усилий, стало единственным способом существования.$kb$, $kb$На вопрос «кто ты?» биологический мужчина больше не может ответить «я — мужчина», не испытав внутреннего отторжения.

«Маска прирастает к лицу»: то, что раньше требовало волевых усилий, становится единственным естественным способом существования.$kb$,
       $kb$draft$kb$, $kb$private$kb$, 5, $kb$Сгруппировано_по_темам(2).docx$kb$, $kb$12$kb$
FROM public.kb_topics t WHERE t.code = $kb$zavershenie-processa$kb$
ON CONFLICT (code) DO UPDATE SET
    topic_id = EXCLUDED.topic_id,
    type = EXCLUDED.type,
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    body_md = EXCLUDED.body_md,
    status = EXCLUDED.status,
    visibility = EXCLUDED.visibility,
    importance = EXCLUDED.importance,
    source_doc = EXCLUDED.source_doc,
    source_section = EXCLUDED.source_section;
DELETE FROM public.kb_sources WHERE note_id = (SELECT id FROM public.kb_notes WHERE code = $kb$identity.zavershenie-processa.maska$kb$);
INSERT INTO public.kb_sources (note_id, kind, title, url, locator, quote)
SELECT n.id, $kb$doc$kb$, NULL, NULL,
       $kb$12. Признаки окончательного завершения$kb$, NULL
FROM public.kb_notes n WHERE n.code = $kb$identity.zavershenie-processa.maska$kb$;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$zavershenie$kb$, $kb$zavershenie$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.zavershenie-processa.maska$kb$ AND tg.code = $kb$zavershenie$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_tags (code, title) VALUES ($kb$markery$kb$, $kb$markery$kb$) ON CONFLICT (code) DO NOTHING;
INSERT INTO public.kb_note_tags (note_id, tag_id)
SELECT n.id, tg.id FROM public.kb_notes n, public.kb_tags tg
WHERE n.code = $kb$identity.zavershenie-processa.maska$kb$ AND tg.code = $kb$markery$kb$
ON CONFLICT DO NOTHING;
INSERT INTO public.kb_links (from_note_id, to_note_id, relation)
SELECT a.id, b.id, $kb$related$kb$
FROM public.kb_notes a, public.kb_notes b
WHERE a.code = $kb$identity.zavershenie-processa.maska$kb$ AND b.code = $kb$identity.otlichiya-muzhchina-sissi.otkaz-ot-ego$kb$
ON CONFLICT DO NOTHING;

COMMIT;
