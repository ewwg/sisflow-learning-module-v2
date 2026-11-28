-- Progress Engine: use the existing curriculum map, without creating a second
-- skills catalogue. Existing session_skill_results is the persistence target.
-- Historical skirt MVP answers are safely linked to topic code 2.1 (Silhouette).

UPDATE public.telemetry_events te
SET payload = te.payload || jsonb_build_object('topic_id', mt.id::text)
FROM public.module_topics mt
WHERE mt.id::text = '1'
  AND mt.code = '2.1'
  AND te.event_type = 'learning_answer_evaluated'
  AND te.payload->>'course_id' = 'skirt-silhouette-mvp'
  AND te.payload->>'operation' = 'identify_features'
  AND COALESCE(te.payload->>'topic_id','') = ''
  AND COALESCE(te.payload->>'exerciseId', te.payload->>'exercise_id', te.task_id, '')
      IN ('ex-a-line','ex-straight');

-- Rebuild all tagged historical session results through the canonical mapping.
-- skill_id stores the existing skills.id as text; section_id stores module_topics.id.
WITH valid AS (
    SELECT te.session_id::text AS session_id,
           mt.id::text AS section_id,
           sk.id::text AS skill_id,
           op.id::text AS operation_id,
           op.code AS operation_code,
           COALESCE((te.payload->>'correct')::boolean,false) AS correct,
           COALESCE(NULLIF(te.payload->>'exerciseId',''),NULLIF(te.payload->>'exercise_id',''),te.task_id,'') AS exercise_id,
           COALESCE(NULLIF(te.payload->>'course_id',''),'') AS course_id,
           te.created_at
    FROM public.telemetry_events te
    JOIN public.module_topics mt ON mt.id::text = te.payload->>'topic_id'
    JOIN public.module_skill_operations mso ON mso.topic_id = mt.id
    JOIN public.skills sk ON sk.id = mso.skill_id
    JOIN public.operations op ON op.id = mso.operation_id AND op.code = te.payload->>'operation'
    WHERE te.event_type = 'learning_answer_evaluated'
      AND COALESCE(te.payload->>'topic_id','') <> ''
), totals AS (
    SELECT session_id,section_id,skill_id,COUNT(*)::integer attempts,
           COUNT(*) FILTER (WHERE correct)::integer correct,
           COUNT(DISTINCT NULLIF(COALESCE(course_id,'') || ':' || exercise_id, ':'))::integer exercise_count,
           COUNT(DISTINCT (created_at AT TIME ZONE 'UTC')::date)::integer active_days,
           MAX(created_at) assessed_at,
           COALESCE(jsonb_agg(DISTINCT to_jsonb(COALESCE(course_id,'') || ':' || exercise_id)) FILTER (WHERE exercise_id<>''),'[]'::jsonb) exercise_ids,
           COALESCE(jsonb_agg(DISTINCT to_jsonb(((created_at AT TIME ZONE 'UTC')::date)::text)),'[]'::jsonb) active_dates,
           COALESCE(jsonb_agg(DISTINCT to_jsonb(course_id)) FILTER (WHERE course_id<>''),'[]'::jsonb) course_ids
    FROM valid GROUP BY session_id,section_id,skill_id
), op_totals AS (
    SELECT session_id,section_id,skill_id,operation_id,operation_code,
           COUNT(*)::integer attempts,COUNT(*) FILTER (WHERE correct)::integer correct,
           COUNT(DISTINCT NULLIF(COALESCE(course_id,'') || ':' || exercise_id, ':'))::integer exercise_count,
           COUNT(DISTINCT (created_at AT TIME ZONE 'UTC')::date)::integer active_days,
           COALESCE(jsonb_agg(DISTINCT to_jsonb(COALESCE(course_id,'') || ':' || exercise_id)) FILTER (WHERE exercise_id<>''),'[]'::jsonb) exercise_ids,
           COALESCE(jsonb_agg(DISTINCT to_jsonb(((created_at AT TIME ZONE 'UTC')::date)::text)),'[]'::jsonb) active_dates
    FROM valid GROUP BY session_id,section_id,skill_id,operation_id,operation_code
), op_json AS (
    SELECT session_id,section_id,skill_id,
           jsonb_agg(jsonb_build_object('operation_id',operation_id,'operation',operation_code,
             'total_attempts',attempts,'total_correct',correct,
             'accuracy',CASE WHEN attempts=0 THEN 0 ELSE ROUND(correct::numeric/attempts,4) END,
             'exercise_count',exercise_count,'active_days',active_days,
             'exercise_ids',exercise_ids,'active_dates',active_dates) ORDER BY operation_id) operations
    FROM op_totals GROUP BY session_id,section_id,skill_id
)
INSERT INTO public.session_skill_results
    (session_id,section_id,skill_id,level,total_attempts,total_correct,operations,evidence,assessed_at)
SELECT t.session_id,t.section_id,t.skill_id,
       CASE WHEN t.attempts>=5 AND t.correct>=4 AND t.correct::numeric/t.attempts>=0.90 AND t.exercise_count>=3 AND t.active_days>=2 THEN 'mastered'
            WHEN t.attempts>=3 AND t.correct>=2 AND t.correct::numeric/t.attempts>=0.80 AND t.exercise_count>=2 THEN 'proficient'
            WHEN t.correct>=2 AND t.correct::numeric/t.attempts>=0.50 THEN 'developing'
            ELSE 'introduced' END,
       t.attempts,t.correct,COALESCE(o.operations,'[]'::jsonb),
       jsonb_build_object('exercise_count',t.exercise_count,'active_days',t.active_days,
         'exercise_ids',t.exercise_ids,'active_dates',t.active_dates,'course_ids',t.course_ids),t.assessed_at
FROM totals t LEFT JOIN op_json o USING(session_id,section_id,skill_id)
ON CONFLICT(session_id,section_id,skill_id) DO UPDATE SET
    level=EXCLUDED.level,total_attempts=EXCLUDED.total_attempts,total_correct=EXCLUDED.total_correct,
    operations=EXCLUDED.operations,evidence=EXCLUDED.evidence,assessed_at=EXCLUDED.assessed_at;
