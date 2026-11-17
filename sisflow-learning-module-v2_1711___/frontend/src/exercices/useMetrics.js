import { useRef, useState, useEffect } from 'react';
import { trackEvent } from '../lib/telemetry';

export function useMetrics(exercise) {
  const startTime = useRef(Date.now());
  const attemptsRef = useRef(0);
  const startedRef = useRef(false);
  const openedExerciseIdRef = useRef(null);
  const [attempts, setAttempts] = useState(0);

  useEffect(() => {
    if (!exercise?.id) return;

    startTime.current = Date.now();
    attemptsRef.current = 0;
    startedRef.current = false;
    setAttempts(0);

    // React StrictMode replays effects as setup -> cleanup -> setup in
    // development. This ref survives that replay, preventing duplicate
    // opened/rendered events for one visible exercise visit.
    if (openedExerciseIdRef.current !== exercise.id) {
      openedExerciseIdRef.current = exercise.id;
      trackEvent("exercise_opened", exercise.id);
      trackEvent("exercise_rendered", exercise.id);
    }

    // Do not emit exercise_closed from effect cleanup: StrictMode invokes
    // cleanup during its development replay, and an ordinary unmount does
    // not prove that the learner abandoned the exercise.
  }, [exercise?.id]);

  const trackStart = () => {
    if (!startedRef.current) {
      startedRef.current = true;
      trackEvent("exercise_started", exercise.id);
    }
  };

  const trackChange = (newValue) => {
    trackStart();
    trackEvent("answer_changed", exercise.id, { value: newValue });
  };

  const trackSubmit = (answer) => {
    trackStart();
    const attempt = attemptsRef.current + 1;
    attemptsRef.current = attempt;
    setAttempts(attempt);

    trackEvent("answer_submitted", exercise.id, { answer, attempt });
    return attempt;
  };

const trackEvaluation = (isCorrect, answer) => {
  trackEvent("answer_evaluated", exercise.id, {
    correct: isCorrect,
    answer
  });
};


  const trackSkip = () => {
    trackEvent("exercise_skipped", exercise.id);
  };

  const getPayload = (passed) => {
    const behavior = exercise?.behavior || {};
    return {
      passed,
      time_spent_sec:
        behavior.track_time !== false
          ? Math.round((Date.now() - startTime.current) / 1000)
          : null,
      attempts:
        behavior.track_attempts !== false ? attemptsRef.current : null,
    };
  };

 const trackRetry = () => {
  trackEvent("answer_revised", exercise.id);
};
const trackComplete = (payload = {}) => {
  trackEvent("exercise_completed", exercise.id, payload);
};
return {
  trackChange,
  trackSubmit,
  trackRetry,
  trackEvaluation,
  trackComplete,
  getPayload,
  attempts
};



}
