-- 1. Canonical curriculum coverage: topics -> skills -> operations.
SELECT mt.module_id, mt.id AS topic_id, mt.code AS topic_code, mt.title AS topic_title,
       sk.id AS skill_id, sk.code AS skill_code, sk.name AS skill_name,
       op.id AS operation_id, op.code AS operation_code, op.name AS operation_name,
       mso.sort_order
FROM public.module_skill_operations mso
JOIN public.module_topics mt ON mt.id = mso.topic_id
JOIN public.skills sk ON sk.id = mso.skill_id
JOIN public.operations op ON op.id = mso.operation_id
ORDER BY mt.module_id, mt.sort_order, mt.id, sk.id, mso.sort_order;

-- 2. Persisted results by topic and canonical skill.
SELECT ssr.session_id, ssr.section_id AS topic_id, mt.code AS topic_code, mt.title AS topic_title,
       ssr.skill_id, sk.code AS skill_code, sk.name AS skill_name,
       ssr.level, ssr.total_attempts, ssr.total_correct, ssr.operations, ssr.evidence, ssr.assessed_at
FROM public.session_skill_results ssr
LEFT JOIN public.module_topics mt ON mt.id::text = ssr.section_id
LEFT JOIN public.skills sk ON sk.id::text = ssr.skill_id
ORDER BY ssr.assessed_at DESC, mt.sort_order, sk.id;

-- 3. Evaluated answers that are not yet mapped to a canonical topic/operation.
SELECT te.payload->>'course_id' AS course_id,
       te.payload->>'topic_id' AS topic_id,
       te.payload->>'operation' AS operation_code,
       COUNT(*) AS unmapped_answers
FROM public.telemetry_events te
LEFT JOIN public.module_topics mt ON mt.id::text = te.payload->>'topic_id'
LEFT JOIN public.module_skill_operations mso ON mso.topic_id = mt.id
LEFT JOIN public.operations op ON op.id = mso.operation_id
                              AND op.code = te.payload->>'operation'
WHERE te.event_type = 'learning_answer_evaluated'
  AND (mt.id IS NULL OR op.id IS NULL)
GROUP BY te.payload->>'course_id', te.payload->>'topic_id', te.payload->>'operation'
ORDER BY unmapped_answers DESC;

-- 4. Number of mapped and unmapped results.
SELECT COUNT(*) AS result_rows,
       COUNT(*) FILTER (WHERE sk.id IS NOT NULL) AS matched_skill_ids,
       COUNT(*) FILTER (WHERE mt.id IS NOT NULL) AS matched_topic_ids
FROM public.session_skill_results ssr
LEFT JOIN public.skills sk ON sk.id::text = ssr.skill_id
LEFT JOIN public.module_topics mt ON mt.id::text = ssr.section_id;
